package main


import (
"log"
"go-otp-auth/internal/config"
"go-otp-auth/internal/db"
httpTransport "go-otp-auth/internal/transport/http"
)


func main() {
cfg := config.Load()


// Connect DB
gormDB, err := db.Connect(cfg)
if err != nil {
log.Fatalf("db connect error: %v", err)
}


r := httpTransport.NewRouter(cfg, gormDB)
if err := r.Run(cfg.HTTPAddr()); err != nil {
log.Fatalf("server error: %v", err)
}
}