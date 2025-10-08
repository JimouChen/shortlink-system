namespace go shortlink

struct GenerateShortURLRequest {
    1: string URL (api.query = "url");
}

struct GenerateShortURLResponse {
    1: string ShortCode;
    2: string ShortURL;
    3: bool Success;
    4: string Message;
}

struct GetLongURLRequest {
    1: string ShortCode;
}

struct GetLongURLResponse {
    1: string URL;
    2: bool Success;
    3: string Message;
}

service ShortlinkService {
    GenerateShortURLResponse GenerateShortURL(1: GenerateShortURLRequest request) (api.get = "/api/generate");
    GetLongURLResponse GetLongURL(1: GetLongURLRequest request) (api.get = "/api/get");
}