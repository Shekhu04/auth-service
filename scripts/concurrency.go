package main

import (
    "fmt"
    "net/http"
    "strings"
    "sync"
)

func main() {
    var wg sync.WaitGroup

    for i := 1; i <= 10; i++ {
        wg.Add(1)

        go func(id int) {
            defer wg.Done()

            body := `{
                "name": "Test User",
                "email": "con@example.com",
                "password": "Password123"
            }`

            res, err := http.Post(
                "http://localhost:8080/register",
                "application/json",
                strings.NewReader(body),
            )

            if err != nil {
                fmt.Println(err)
                return
            }

            defer res.Body.Close()

            fmt.Println("Request", id, ":", res.StatusCode)
        }(i)
    }

    wg.Wait()
}