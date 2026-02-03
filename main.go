package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"kasir-api/database" // nama_project/nama_folder
	_ "kasir-api/docs"   // ✅ swagger docs (hasil swag init)
	"kasir-api/handlers"
	"kasir-api/repositories"
	"kasir-api/services"

	"github.com/spf13/viper"
)

// @title           Kasir API
// @version         1.0
// @description     API latihan untuk produk dan kategori
// @BasePath        /

type Config struct {
	Port   string `mapstructure:"PORT"`
	DBConn string `mapstructure:"DB_CONN"`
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
		Port:   viper.GetString("PORT"),
		DBConn: viper.GetString("DB_CONN"),
	}

	// debuging
	log.Printf("PORT=%q", config.Port)
	log.Printf("DB_CONN len=%d", len(config.DBConn))
	log.Printf("DB_CONN head=%q", func() string {
		s := config.DBConn
		if len(s) > 40 {
			s = s[:40]
		}
		return s
	}())

	// Setup database
	db, err := database.InitDB(config.DBConn)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// perkenalan handler, service, repo
	productRepo := repositories.NewProductRepository(db)
	ProductService := services.NewProductService(productRepo)
	ProductHandler := handlers.NewProductHandler(ProductService)

	categoryRepo := repositories.NewCategoryRepository(db)
	categoryService := services.NewCategoryService(categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	// setup routes
	registerRoutes(ProductHandler, categoryHandler)

	addr := "0.0.0.0:" + config.Port

	fmt.Println("Server running di", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Println("Gagal running server:", err)
	}
}
