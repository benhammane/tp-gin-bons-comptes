package main

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Expense struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
	Author      string `json:"author"`
}

func main() {
	// Même base DATABASE_URL et même TP_ROOM nécessaires pour partager entre PC.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL obligatoire")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(3)
	if err := db.Ping(); err != nil {
		log.Fatal("PostgreSQL: ", err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS tp_expenses (
        id BIGSERIAL PRIMARY KEY,
        room TEXT NOT NULL, description TEXT NOT NULL,
        amount_cents BIGINT NOT NULL CHECK(amount_cents>0),
        author TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`)
	if err != nil {
		log.Fatal(err)
	}
	room := os.Getenv("TP_ROOM")
	if room == "" {
		room = "gin-seance-4"
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("method=%s path=%s status=%d ms=%d", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start).Milliseconds())
	})
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		if db.PingContext(c.Request.Context()) != nil {
			c.JSON(503, gin.H{"status": "db-down"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	r.GET("/api/expenses", func(c *gin.Context) {
		// TODO 1 : SELECT id, description, amount_cents, author
		// FROM tp_expenses WHERE room=$1 ORDER BY id DESC LIMIT 100.
		// QueryContext, rows.Next, rows.Scan, réponse 200 JSON.
		_ = room
		c.JSON(http.StatusNotImplemented, gin.H{"todo": "Lister les dépenses de la salle partagée"})
	})
	r.POST("/api/expenses", func(c *gin.Context) {
		// TODO 2 : JSON et validation Unicode ; amount_cents > 0.
		// INSERT ... RETURNING id ; réponse HTTP 201 JSON.
		var req Expense
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "JSON invalide"})
			return
		}
		req.Description = strings.TrimSpace(req.Description)
		c.JSON(http.StatusNotImplemented, gin.H{"todo": "Enregistrer la dépense dans PostgreSQL", "description": req.Description})
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	host := os.Getenv("LISTEN_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	log.Fatal(r.Run(host + ":" + port))
}
