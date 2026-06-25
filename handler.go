package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
)

func getStudents(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(getAllStudents())
}

func createStudent(w http.ResponseWriter, r *http.Request) {
    var s Student
    err := json.NewDecoder(r.Body).Decode(&s)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    created := addStudent(s)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(created)
}

func updateStudent(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    var updated Student
    json.NewDecoder(r.Body).Decode(&updated)
    result, found := updateStudentByID(id, updated)
    if !found {
        http.Error(w, "Student Not Found", 404)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

func deleteStudent(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    if !deleteStudentByID(id) {
        http.Error(w, "Student Not Found", 404)
        return
    }
    fmt.Fprint(w, "Student Deleted")
}