package chirik_config

// server
const (
	ServerUrl      = "SERVER_URL"
	UserApp        = "USER_APP"
	AuthApp        = "AUTH_APP"
	AuthAppGrpc    = "AUTH_APP_GRPC"
	FrontendAppUrl = "FRONTEND_URL"
)

// environment
const (
	Environment = "ENVIRONMENT"
)

// database
const (
	DbHost         = "DB_HOST"
	DbPort         = "DB_PORT"
	DbInternalPort = "DB_INTERNAL_PORT"
	DbName         = "DB_NAME"
	DbUser         = "DB_USER"
	DbPass         = "DB_PASS"
	DbTimezone     = "DB_TIMEZONE"
)

// redis
const (
	RedisHost         = "REDIS_HOST"
	RedisPort         = "REDIS_PORT"
	RedisInternalPort = "REDIS_INTERNAL_PORT"
	RedisDB           = "REDIS_DB"
	RedisUser         = "REDIS_USER"
	RedisPassword     = "REDIS_PASSWORD"
)
