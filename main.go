// @title URL Shortener API
// @version 1.0
// @description Simple URL shortener service
// @host localhost:8080
// @BasePath /
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"

	api "LinkShortener/API"
	shortIDLogic "LinkShortener/BLL"
	factory "LinkShortener/DAL"
	"LinkShortener/config"
	_ "LinkShortener/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	// storage type flag. "file" type sets if there is no flag in the run command
	storageType := flag.String("storage", "file", "Storage type: file or postgres")
	flag.Parse()

	cfg := config.LoadConfig(*storageType)

	storage, err := factory.NewStorage(cfg)
	if err != nil {
		log.Fatal(err)
	}

	shortenerLogic := shortIDLogic.NewLinkService(storage, cfg)
	handler := api.NewHandler(shortenerLogic, *cfg)

	r := mux.NewRouter()

	r.HandleFunc("/api/CreateShorten", handler.POST_GenerateShorterID).Methods("POST")
	r.HandleFunc("/api/GetOriginal/{shortID}", handler.GET_OriginalURL).Methods("GET")
	r.HandleFunc("/{shortID}", handler.GET_RedirectOriginalURL).Methods("GET")

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	//http.ListenAndServe(":8080", r)
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Println("Server started at :" + cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	storage.ServerExitOperations(cfg)
	log.Println("Server exited properly")
}
