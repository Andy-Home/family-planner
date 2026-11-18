package config

import (
	"log/slog"

	"github.com/spf13/viper"
)

type Config struct {
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	JWTSecret            string
	MaimemoBaseURL       string
	DeepSeekAPIKey       string
	DeepSeekBaseURL      string
	DeepSeekModel        string
	TokenEncryptionKey   string
	BackgroundWindowDays int
	BackgroundWordCount  int
}

func LoadConfig() *Config {
	viper.SetDefault("MaimemoBaseURL", "https://open.maimemo.com")
	viper.SetDefault("DeepSeekBaseURL", "https://api.deepseek.com")
	viper.SetDefault("DeepSeekModel", "deepseek-chat")
	viper.SetConfigName(".env")
	viper.SetConfigType("dotenv")

	// 关键修改：添加多个搜索路径
	viper.AddConfigPath(".")  // 查找当前目录 (backend/)
	viper.AddConfigPath("..") // 查找父目录 (项目根目录)

	// 自动读取环境变量（Docker 会通过 -e 注入，优先级高于文件）
	viper.AutomaticEnv()

	// 尝试读取文件（找不到也不报错，因为 Docker 模式下可能没有这个文件）
	if err := viper.ReadInConfig(); err != nil {
		slog.Warn("ℹ️ .env file not found at ./ or ../, using system environment variables (likely Docker mode)")
	}

	return &Config{
		DBHost:               viper.GetString("DB_HOST"),
		DBPort:               viper.GetString("DB_PORT"),
		DBUser:               viper.GetString("DB_USER"),
		DBPassword:           viper.GetString("DB_PASSWORD"),
		DBName:               viper.GetString("DB_NAME"),
		JWTSecret:            viper.GetString("JWT_SECRET"),
		MaimemoBaseURL:       viper.GetString("MAIMEMO_BASE_URL"),
		DeepSeekAPIKey:       viper.GetString("DEEPSEEK_API_KEY"),
		DeepSeekBaseURL:      viper.GetString("DEEPSEEK_BASE_URL"),
		DeepSeekModel:        viper.GetString("DEEPSEEK_MODEL"),
		TokenEncryptionKey:   viper.GetString("TOKEN_ENCRYPTION_KEY"),
		BackgroundWindowDays: viper.GetInt("BACKGROUND_WINDOW_DAYS"),
		BackgroundWordCount:  viper.GetInt("BACKGROUND_WORD_COUNT"),
	}
}
