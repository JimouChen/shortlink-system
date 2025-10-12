package service

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"gopkg.in/yaml.v3"
	"shortlink.backend/kitex_gen/shortlink"
)

// Redis键前缀
const (
	shortToLongPrefix = "shortlink:short_to_long:"  // 短链接到长链接的映射
	longToShortPrefix = "shortlink:long_to_short:"  // 长链接到短链接的映射
	shortCodeLength   = 6                           // 短链接长度
	urlExpireTime     = 30 * 24 * time.Hour         // URL过期时间（30天）
)

// 配置结构体
type Config struct {
	Redis struct {
		Addr              string `yaml:"addr"`
		Password          string `yaml:"password"`
		DB                int    `yaml:"db"`
		PoolSize          int    `yaml:"pool_size"`
		MinIdleConns      int    `yaml:"min_idle_conns"`
		MaxRetries        int    `yaml:"max_retries"`
		DialTimeout       int    `yaml:"dial_timeout"`
		ReadTimeout       int    `yaml:"read_timeout"`
		WriteTimeout      int    `yaml:"write_timeout"`
		IdleTimeout       int    `yaml:"idle_timeout"`
	}
	BloomFilter struct {
		Key              string  `yaml:"key"`
		Size             uint    `yaml:"size"`
		FalsePositiveRate float64 `yaml:"false_positive_rate"`
	}
}

// 加载配置函数
func loadConfig() (*Config, error) {
	// 获取配置文件路径
	configPath, err := filepath.Abs("config/config.yaml")
	if err != nil {
		// 如果获取绝对路径失败，尝试使用相对路径
		configPath = "config/config.yaml"
	}

	// 读取配置文件
	file, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析YAML配置
	var config Config
	if err := yaml.Unmarshal(file, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// ShortlinkServiceImpl 是短链接服务的实现
type ShortlinkServiceImpl struct {
	redisClient       *redis.Client
	sf                *singleFlight
	bloomFilter       *BloomFilter
	bloomFilterEnabled bool
}

// 单例模式
var (
	once     sync.Once
	serviceInstance *ShortlinkServiceImpl
)

// NewShortlinkServiceImpl 创建短链接服务实例
func NewShortlinkServiceImpl(bloomFilterEnabled bool) *ShortlinkServiceImpl {
	once.Do(func() {
		// 加载配置文件
		config, err := loadConfig()
		if err != nil {
			log.Printf("Warning: Failed to load config file, using default values: %v", err)
			// 使用默认配置
			config = &Config{}
			config.Redis.Addr = "localhost:6379"
			config.Redis.Password = ""
			config.Redis.DB = 0
			config.Redis.PoolSize = 100
			config.Redis.MinIdleConns = 10
			config.Redis.MaxRetries = 3
			config.Redis.DialTimeout = 5
			config.Redis.ReadTimeout = 3
			config.Redis.WriteTimeout = 3
			config.Redis.IdleTimeout = 300
			config.BloomFilter.Key = "shortlink:bloom_filter"
			config.BloomFilter.Size = 100000
			config.BloomFilter.FalsePositiveRate = 0.05
		}

		// 优先使用环境变量中的Redis地址
		if redisAddr := os.Getenv("REDIS_ADDR"); redisAddr != "" {
			log.Printf("Using Redis address from environment variable: %s", redisAddr)
			config.Redis.Addr = redisAddr
		}

		// 创建Redis客户端
		rdb := redis.NewClient(&redis.Options{
			Addr:         config.Redis.Addr,
			Password:     config.Redis.Password,
			DB:           config.Redis.DB,
			PoolSize:     config.Redis.PoolSize,
			MinIdleConns: config.Redis.MinIdleConns,
			MaxRetries:   config.Redis.MaxRetries,
			DialTimeout:  time.Duration(config.Redis.DialTimeout) * time.Second,
			ReadTimeout:  time.Duration(config.Redis.ReadTimeout) * time.Second,
			WriteTimeout: time.Duration(config.Redis.WriteTimeout) * time.Second,
			IdleTimeout:  time.Duration(config.Redis.IdleTimeout) * time.Second,
		})

		serviceInstance = &ShortlinkServiceImpl{
			redisClient:       rdb,
			sf:                newSingleFlight(),
			// 从配置文件加载布隆过滤器参数
			bloomFilter:       NewBloomFilter(rdb, config.BloomFilter.Key, config.BloomFilter.Size, config.BloomFilter.FalsePositiveRate),
			bloomFilterEnabled: bloomFilterEnabled,
		}

		// 初始化测试
		ctx := context.Background()		
		_, err = rdb.Ping(ctx).Result()
		if err != nil {
			log.Printf("Warning: Redis connection failed, will retry on first request: %v", err)
		}
	})

	return serviceInstance
}

// GenerateShortURL 生成短链接
func (s *ShortlinkServiceImpl) GenerateShortURL(ctx context.Context, request *shortlink.GenerateShortURLRequest) (*shortlink.GenerateShortURLResponse, error) {
	startTime := time.Now()
	log.Printf("[GenerateShortURL] 开始处理请求，URL: %s", request.URL)
	
	// 验证URL
	if request.URL == "" {
		log.Printf("[GenerateShortURL] URL为空，耗时: %v", time.Since(startTime))
		return &shortlink.GenerateShortURLResponse{
			Success: false,
			Message: "URL不能为空",
		},
		nil
	}

	// 检查是否已经存在对应的短链接
	checkStart := time.Now()
	longToShortKey := longToShortPrefix + request.URL
	shortCode, err := s.redisClient.Get(ctx, longToShortKey).Result()
	log.Printf("[GenerateShortURL] 检查短链接是否存在，耗时: %v", time.Since(checkStart))

	// 如果存在，则直接返回
	if err == nil {
		log.Printf("[GenerateShortURL] 短链接已存在，直接返回，总耗时: %v", time.Since(startTime))
		shortURL := fmt.Sprintf("http://localhost:8080/r/%s", shortCode)
		return &shortlink.GenerateShortURLResponse{
			ShortCode: shortCode,
			ShortURL:  shortURL,
			Success:   true,
			Message:   "生成成功",
		},
		nil
	}

	// 生成短链接
	genStart := time.Now()
	shortCode = s.generateShortCode(request.URL)
	log.Printf("[GenerateShortURL] 生成短链接码，耗时: %v", time.Since(genStart))

	// 存储映射关系
	storeStart := time.Now()
	shortToLongKey := shortToLongPrefix + shortCode

	pipe := s.redisClient.TxPipeline()
	pipe.Set(ctx, shortToLongKey, request.URL, urlExpireTime)
	pipe.Set(ctx, longToShortKey, shortCode, urlExpireTime)
	pipe.Expire(ctx, shortToLongKey, urlExpireTime)
	pipe.Expire(ctx, longToShortKey, urlExpireTime)
	log.Printf("[GenerateShortURL] 准备Redis事务，耗时: %v", time.Since(storeStart))

	execStart := time.Now()
	_, err = pipe.Exec(ctx)
	log.Printf("[GenerateShortURL] 执行Redis事务，耗时: %v", time.Since(execStart))

	// 异步添加到布隆过滤器，不阻塞主请求
	go func() {
		bfStart := time.Now()
		s.bloomFilter.Add(ctx, shortCode)
		log.Printf("[GenerateShortURL] 异步添加到布隆过滤器，耗时: %v", time.Since(bfStart))
	}()
	if err != nil {
		log.Printf("[GenerateShortURL] 存储失败: %v，总耗时: %v", err, time.Since(startTime))
		return &shortlink.GenerateShortURLResponse{
			Success: false,
			Message: "存储失败，请稍后再试",
		},
		nil
	}

	shortURL := fmt.Sprintf("http://localhost:8080/r/%s", shortCode)
	log.Printf("[GenerateShortURL] 处理完成，总耗时: %v", time.Since(startTime))
	return &shortlink.GenerateShortURLResponse{
		ShortCode: shortCode,
		ShortURL:  shortURL,
		Success:   true,
		Message:   "生成成功",
	},
		nil
}

// GetLongURL 获取长链接（带防止缓存穿透和击穿策略）
func (s *ShortlinkServiceImpl) GetLongURL(ctx context.Context, request *shortlink.GetLongURLRequest) (*shortlink.GetLongURLResponse, error) {
	// 验证短码
	if request.ShortCode == "" {
		return &shortlink.GetLongURLResponse{
			Success: false,
			Message: "短链接码不能为空",
		},
		nil
	}

	// 根据配置决定是否使用布隆过滤器
	if s.bloomFilterEnabled {
		if !s.bloomFilter.MightContain(ctx, request.ShortCode) {
			return &shortlink.GetLongURLResponse{
				Success: false,
				Message: "短链接不存在",
			},
			nil
		}
	}

	// 使用singleflight防止缓存击穿，传递context
	result, err := s.sf.Do(request.ShortCode, ctx, func(ctx context.Context) (interface{}, error) {
		// 从Redis获取长链接
		key := shortToLongPrefix + request.ShortCode
		url, err := s.redisClient.Get(ctx, key).Result()
		if err != nil {
			// 如果Redis中不存在，从布隆过滤器中移除（布隆过滤器误判清理）
			if errors.Is(err, redis.Nil) {
				// 异步清理，避免阻塞
				go func() {
					s.bloomFilter.Remove(ctx, request.ShortCode)
				}()
			}
			return nil, err
		}

		// 更新过期时间
		s.redisClient.Expire(ctx, key, urlExpireTime)

		return url, nil
	})

	if err != nil {
		return &shortlink.GetLongURLResponse{
			Success: false,
			Message: "短链接不存在",
		}, nil
	}

	url, ok := result.(string)
	if !ok {
		return &shortlink.GetLongURLResponse{
			Success: false,
			Message: "数据格式错误",
		}, nil
	}

	return &shortlink.GetLongURLResponse{
		URL:     url,
		Success: true,
		Message: "查询成功",
	}, nil
}

// generateShortCode 生成短链接码
func (s *ShortlinkServiceImpl) generateShortCode(url string) string {
	// 使用MD5生成哈希值
	hash := md5.Sum([]byte(url + fmt.Sprintf("%d", time.Now().UnixNano()) + fmt.Sprintf("%d", rand.Int63())))

	// 字符集，用于生成短链接码
	charset := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	charsetLen := len(charset)

	// 从哈希值中提取部分字符作为短链接码
	shortCode := make([]byte, shortCodeLength)
	for i := 0; i < shortCodeLength; i++ {
		// 从哈希值的不同位置获取随机数，修复索引越界问题
		// MD5哈希值长度为16字节，所以i*4不能超过15
		index := (i * 4) % len(hash)
		idx := int(hash[index]) % charsetLen
		if idx < 0 {
			idx = -idx
		}
		shortCode[i] = charset[idx]
	}

	return string(shortCode)
}

// BloomFilter 简单的布隆过滤器实现
type BloomFilter struct {
	client     *redis.Client
	key        string
	size       uint
	hashCount  uint
	hashSeeds  []uint
	// 移除全局互斥锁，使用Redis的原子操作保证并发安全
}

// NewBloomFilter 创建布隆过滤器实例
func NewBloomFilter(client *redis.Client, key string, size uint, falsePositiveRate float64) *BloomFilter {
	// 参数验证和修正
	if size <= 0 {
		size = 100000 // 默认大小
	}
	if falsePositiveRate <= 0 || falsePositiveRate >= 1 {
		falsePositiveRate = 0.05 // 默认误判率
	}
	
	// 计算哈希函数数量
	hashCount := uint(-math.Log(falsePositiveRate) * float64(size) / (math.Ln2 * math.Ln2))
	
	// 限制哈希函数数量上限，防止内存溢出
	if hashCount > 100 {
		hashCount = 100
	} else if hashCount < 1 {
		hashCount = 3 // 至少3个哈希函数
	}

	// 生成哈希种子
	hashSeeds := make([]uint, hashCount)
	for i := uint(0); i < hashCount; i++ {
		hashSeeds[i] = uint(rand.Int63()) % size
	}

	return &BloomFilter{
		client:    client,
		key:       key,
		size:      size,
		hashCount: hashCount,
		hashSeeds: hashSeeds,
	}
}

// Add 添加元素到布隆过滤器
func (bf *BloomFilter) Add(ctx context.Context, value string) error {
	// 使用Redis管道批量执行，不再需要锁
	pipe := bf.client.Pipeline()
	for i := uint(0); i < bf.hashCount; i++ {
		index := bf.getIndex(value, i)
		pipe.SetBit(ctx, bf.key, int64(index), 1)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// MightContain 判断元素是否可能在布隆过滤器中
func (bf *BloomFilter) MightContain(ctx context.Context, value string) bool {
	// 使用Redis管道批量执行，不再需要锁
	pipe := bf.client.Pipeline()
	for i := uint(0); i < bf.hashCount; i++ {
		index := bf.getIndex(value, i)
		pipe.GetBit(ctx, bf.key, int64(index))
	}

	results, err := pipe.Exec(ctx)
	if err != nil {
		return false
	}

	for _, result := range results {
		cmd, ok := result.(*redis.IntCmd)
		if !ok {
			return false
		}
		bitValue, err := cmd.Result()
		if err != nil || bitValue == 0 {
			return false
		}
	}

	return true
}

// Remove 从布隆过滤器中移除元素（注意：布隆过滤器不能真正移除元素，这里只是重置位）
func (bf *BloomFilter) Remove(ctx context.Context, value string) error {
	// 使用Redis管道批量执行，不再需要锁
	pipe := bf.client.Pipeline()
	for i := uint(0); i < bf.hashCount; i++ {
		index := bf.getIndex(value, i)
		pipe.SetBit(ctx, bf.key, int64(index), 0)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// getIndex 获取元素在布隆过滤器中的索引
func (bf *BloomFilter) getIndex(value string, seedIndex uint) uint {
	// 使用简单的哈希算法
	hash := uint(0)
	for i := 0; i < len(value); i++ {
		hash = hash*31 + uint(value[i]) + bf.hashSeeds[seedIndex]
	}
	return hash % bf.size
}

// singleFlight 用于防止缓存击穿
type singleFlight struct {
	calls map[string]*call
	mutex sync.Mutex
}

// call 表示正在进行的调用
type call struct {
	wg  sync.WaitGroup
	val interface{}
	err error
	ctx context.Context
}

// newSingleFlight 创建singleFlight实例
func newSingleFlight() *singleFlight {
	return &singleFlight{
		calls: make(map[string]*call),
	}
}

// Do 执行函数，确保同一时间只有一个goroutine执行相同的函数
func (g *singleFlight) Do(key string, ctx context.Context, fn func(context.Context) (interface{}, error)) (interface{}, error) {
	g.mutex.Lock()

	// 检查是否已经有相同的调用在进行
	if c, ok := g.calls[key]; ok {
		g.mutex.Unlock()
		
		// 使用一个goroutine监听context的取消信号
		done := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				// 如果context被取消，不需要等待原始调用完成
			case <-done:
				// 原始调用完成
			}
		}()
		
		c.wg.Wait() // 等待调用完成
		close(done)
		return c.val, c.err
	}

	// 创建新的调用
	c := &call{
		ctx: ctx,
	}
	c.wg.Add(1)
	g.calls[key] = c
	g.mutex.Unlock()

	// 执行函数，传递context
	c.val, c.err = fn(ctx)
	c.wg.Done()

	// 清理调用记录
	g.mutex.Lock()
	delete(g.calls, key)
	g.mutex.Unlock()

	return c.val, c.err
}