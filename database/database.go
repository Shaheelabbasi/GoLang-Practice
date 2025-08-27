package database

import (
   "database/sql"
   "github.com/joho/godotenv"
   _ "github.com/lib/pq" // don't forget to add it. It doesn't add automatically
   "os"
   "strconv"
   "log"
   "fmt"
)

var Db *sql.DB //created outside to make it global.

//make sure your function start with uppercase to call outside of the directory.
func ConnectDatabase() {

   err := godotenv.Load()
	if err != nil {
		log.Println("Error occurred on .env file, please check:", err)
		return // Exit if .env file can't be loaded.
	}

	host := os.Getenv("HOST")
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		log.Println("Error converting PORT to integer:", err)
		return
	}
	user := os.Getenv("USER")
	dbname := os.Getenv("DB_NAME")
	pass := os.Getenv("PASSWORD")

	psqlSetup := fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=disable", host, port, user, dbname, pass)
	
	// sql.Open doesn't make a connection.
	db, errSql := sql.Open("postgres", psqlSetup)
	if errSql != nil {
		log.Println("Error while opening database connection handle:", errSql)
		return
	}
	
	// Ping the database to actually verify the connection.
	if err := db.Ping(); err != nil {
		log.Println("Error connecting to the database:", err)
		panic(err) // Panic if we can't connect, as it's a fatal error.
	}

	Db = db
	log.Println("Successfully connected to database!")
}