package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	r := gin.Default()

	// Connect to Database
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" {
		dbHost = "localhost"
	}
	if dbPort == "" {
		dbPort = "5432"
	}
	if dbUser == "" {
		dbUser = "postgres"
	}
	if dbPassword == "" {
		dbPassword = "password"
	}
	if dbName == "" {
		dbName = "myapp_db"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Println("Failed to connect to database:", err)
	} else {
		err = db.Ping()
		if err != nil {
			log.Println("Database ping failed:", err)
		} else {
			log.Println("Successfully connected to database!")
			// Auto Migrate & Seed Dummy Data
			_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
				id SERIAL PRIMARY KEY,
				name VARCHAR(100),
				email VARCHAR(100)
			)`)
			if err != nil {
				log.Println("Failed to create table:", err)
			} else {
				var count int
				db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
				if count == 0 {
					db.Exec(`INSERT INTO users (name, email) VALUES 
					('Alice Admin', 'alice@example.com'), 
					('Bob User', 'bob@example.com')`)
					log.Println("Seeded dummy users!")
				}
			}
		}
	}

	r.GET("/api/health", func(c *gin.Context) {
		status := "UP"
		dbStatus := "DISCONNECTED"
		if db != nil && db.Ping() == nil {
			dbStatus = "CONNECTED"
		}
		
		c.JSON(http.StatusOK, gin.H{
			"status": status,
			"database": dbStatus,
			"message": "Hello from Golang Backend!",
		})
	})

	type User struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	r.GET("/api/users", func(c *gin.Context) {
		var users []User = []User{} // Initialize as empty array to return [] instead of null

		if db != nil && db.Ping() == nil {
			rows, err := db.Query("SELECT id, name, email FROM users ORDER BY id ASC")
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var u User
					if err := rows.Scan(&u.ID, &u.Name, &u.Email); err == nil {
						users = append(users, u)
					}
				}
			} else {
				log.Println("Error querying users:", err)
			}
		}
		
		c.JSON(http.StatusOK, users)
	})

	r.POST("/api/users", func(c *gin.Context) {
		var newUser User
		if err := c.ShouldBindJSON(&newUser); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database not connected"})
			return
		}
		err := db.QueryRow("INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id", newUser.Name, newUser.Email).Scan(&newUser.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert user"})
			return
		}
		c.JSON(http.StatusCreated, newUser)
	})

	r.DELETE("/api/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		if db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database not connected"})
			return
		}
		_, err := db.Exec("DELETE FROM users WHERE id = $1", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
