package main

var students = []Student{
    {ID: 1, Name: "Ahosan", Dept: "CSE"},
    {ID: 2, Name: "Rahim", Dept: "EEE"},
}

func getAllStudents() []Student {
    return students
}

func addStudent(s Student) Student {
    s.ID = len(students) + 1
    students = append(students, s)
    return s
}

func updateStudentByID(id int, updated Student) (Student, bool) {
    for i, s := range students {
        if s.ID == id {
            students[i].Name = updated.Name
            students[i].Dept = updated.Dept
            return students[i], true
        }
    }
    return Student{}, false
}

func deleteStudentByID(id int) bool {
    for i, s := range students {
        if s.ID == id {
            students = append(students[:i], students[i+1:]...)
            return true
        }
    }
    return false
}