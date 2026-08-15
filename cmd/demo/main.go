package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go46/attempt"
	"example.com/go46/client"
)

func main() {
	v := attempt.RetryPlan{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := client.Process(context.Background(), []attempt.RetryPlan{v}, func(got attempt.RetryPlan) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
