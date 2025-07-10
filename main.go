package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "你好，这是一个简单的 GET 接口！")
	})

	fmt.Println("服务启动于 http://localhost:9000")
	http.ListenAndServe(":8088", nil)
}
