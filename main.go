package main

import (
    "fmt"
    "net/http"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /students", getStudents)
    mux.HandleFunc("POST /students", createStudent)
    mux.HandleFunc("PUT /students", updateStudent)
    mux.HandleFunc("DELETE /students", deleteStudent)

    fmt.Println("Server Running On Port 8080")
    http.ListenAndServe(":8080", mux)
}