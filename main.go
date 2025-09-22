package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// In the package lib/pq, there’s an init() function that runs automatically on import:
// func init() {
//     sql.Register("postgres", &PostgresDriver{})
// }
// sql.Register(name string, driver Driver) tells the database/sql package:
// “Hey, if someone calls sql.Open("postgres", ...), use this driver implementation.”
// for pgx it will be sql.Open("pgx",dbUrl)

const dbUrl = "postgres://shashankchaudhary@localhost:5432/basicdatabase?sslmode=disable"

func main() {
	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	// db.Ping basically just tests if the connection works
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to database")
	// _, err = db.Exec("CREATE TABLE users(id SERIAL PRIMARY KEY, name TEXT NOT NULL)")  already created table so commented this out(this job is handled by a migration tool like goose usually)

	// simple execute:
	_, err = db.Exec("INSERT INTO USERS(name) values($1)", "shubham chaudhary")

	// ways to query:
	// 1. db.QueryRow:
	row := db.QueryRow("SELECT * FROM USERS WHERE ID = $1", 200)
	var Id int
	var Name string
	err = row.Scan(&Id, &Name)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("no rows found")
		} else {
			panic(err)
		}
	}
	fmt.Println("from db.QueryRow: ", Id, Name)
	// 2. db.Query:
	res, err := db.Query("SELECT * FROM USERS")
	if err != nil {
		panic(err)
	}
	defer res.Close()
	for res.Next() {
		// type Row struct {
		// 	Id   int
		// 	Name string
		// }
		// var row Row
		var Id int
		var Name string
		if err := res.Scan(&Id, &Name); err != nil {
			panic(err)
		}
		fmt.Println(Id, Name)
	}
}
