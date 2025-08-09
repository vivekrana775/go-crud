package main

import (
	"fmt"
	"time"
)

// func runParallel(goChan chan string, intChan chan int) {
// 	for {

// 		select {
// 		case str, ok := <-goChan:
// 			fmt.Println("channes ok value", ok)
// 			if !ok {
// 				return
// 			}
// 			fmt.Println(str)
// 		case integer, ok := <-intChan:
// 			if !ok {
// 				return
// 			}
// 			fmt.Println(integer)

// 		}
// 	}
// 	// for item := range intChan {

// 	// 	fmt.Println(item)
// 	// }
// }

func main() {
	// router := gin.Default()

	// goChan := make(chan string)
	// intChan := make(chan int)
	// go runParallel(goChan, intChan)

	// goChan <- "one"
	// intChan <- 1
	// intChan <- 2
	// goChan <- "two"

	// router.GET("/", func(ctx *gin.Context) {
	// 	ctx.JSON(200, gin.H{
	// 		"message": "Server is running good.",
	// 	})
	// })

	// router.Run(":8001")

	ticker := time.Tick(800 * time.Millisecond)
	saveAfter := time.After(2800 * time.Millisecond)
	fmt.Println(<-ticker, <-saveAfter)
}
