package db_connect

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

const (
	DBHost     = "localhost"
	DBPort	 = 5433
	DBUser	 = "postgres"
	DBPassword = "1245"
	DBName	 = "postgres"
)

func ConnectDB() (*sql.DB, error) { 
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		DBHost, DBPort, DBUser, DBPassword, DBName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Conectado ao banco de dados ao" + DBName)

	return db, nil
}