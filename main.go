package main


import (
    "fmt"

    "github.com/suzupala/gator/internal/config"

)



func main() {
    c, err := config.Read()
    if err != nil {
        fmt.Printf("%s", err)
    }
    err = c.SetUser("john")
    if err != nil {
        fmt.Printf("%s", err)
    }
    c, err = config.Read()
    if err != nil {
        fmt.Printf("%s", err)
    }
    fmt.Printf("%+v\n", c)
}



