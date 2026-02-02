package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	_ "kasir-api/docs" // ✅ swagger docs (hasil swag init)

	"github.com/spf13/viper"
)

// @title           Kasir API
// @version         1.0
// @description     API latihan untuk produk dan kategori
// @BasePath        /

type Config struct {
	Port string `mapstructure:"PORT"`
}

func main() {
	// 1. prioritaskan env di OS level,
	// ini dilakukan karena kebanyakan hosting deployment yg digunakan os level
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 2. kalau tidak ada baru fallback ke env file level
	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		_ = viper.ReadInConfig()
	}

	// 3. ambil config kita dari viper
	config := Config{
		Port: viper.GetString("PORT"),
	}

	registerRoutes()

	addr := "0.0.0.0:" + config.Port

	fmt.Println("Server running di", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Println("Gagal running server:", err)
	}
}
