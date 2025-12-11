package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App    *App
		Token  *Token
		DB     *DB
		HTTP   *HTTP
		AWS    *Aws
		SMTP   *SMTP
		Resend *Resend
		SMS    *SMS
	}
	// App contains all the environment variables for the application
	App struct {
		Name string
		Env  string
	}
	// Token contains all the environment variables for the token service
	Token struct {
		Duration string
	}
	// Database contains all the environment variables for the database
	DB struct {
		Connection string
		Host       string
		Port       string
		User       string
		Password   string
		Name       string
		Ssl        string
	}
	// HTTP contains all the environment variables for the http server
	HTTP struct {
		Env            string
		URL            string
		Port           string
		AllowedOrigins string
	}

	Resend struct {
		ApiKey string
	}

	SMTP struct {
		Enabled  bool   `json:"enabled"`
		Sender   string `json:"sender"`
		Host     string `json:"host"`
		Port     string `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		TLS      bool   `json:"tls"`
	}
	//AWS
	Aws struct {
		AccessKey string
		SecretKey string
		Region    string
		Bucket    string
	}
	SMS struct {
		Enabled bool   `json:"enabled"`
		APIKey  string `json:"api key"`
	}
)

func New() (*Container, error) {
	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			return nil, err
		}
	}

	app := &App{
		Name: os.Getenv("APP_NAME"),
		Env:  os.Getenv("APP_ENV"),
	}
	token := &Token{
		Duration: os.Getenv("TOKEN_DURATION"),
	}
	db := &DB{
		Connection: os.Getenv("DB_CONNECTION"),
		Host:       os.Getenv("DB_HOST"),
		Port:       os.Getenv("DB_PORT"),
		User:       os.Getenv("DB_USER"),
		Password:   os.Getenv("DB_PASSWORD"),
		Name:       os.Getenv("DB_NAME"),
		Ssl:        os.Getenv("SSL_MODE"),
	}
	http := &HTTP{
		Env:            os.Getenv("APP_ENV"),
		URL:            os.Getenv("HTTP_URL"),
		Port:           os.Getenv("HTTP_PORT"),
		AllowedOrigins: os.Getenv("HTTP_ALLOWED_ORIGINS"),
	}

	aws := &Aws{
		AccessKey: os.Getenv("AWS_ACCESS_KEY"),
		SecretKey: os.Getenv("AWS_SECRET_KEY"),
		Region:    os.Getenv("AWS_REGION"),
		Bucket:    os.Getenv("AWS_BUCKET"),
	}

	resend := &Resend{
		ApiKey: os.Getenv("RESEND_API_KEY"),
	}
	smtp := &SMTP{
		Enabled:  os.Getenv("SMTP_ENABLED") == "true",
		Sender:   os.Getenv("SMTP_SENDER"),
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
		TLS:      os.Getenv("SMTP_TLS") == "true",
	}
	sms := &SMS{
		APIKey:  os.Getenv("SMS_TOKEN"),
		Enabled: os.Getenv("SMS_ENABLED") == "true",
	}

	return &Container{
		app,
		token,
		db,
		http,
		aws,
		smtp,
		resend,
		sms,
	}, nil
}
