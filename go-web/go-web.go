package main

import(
	"fmt"
	"net/http"
)



func main(){
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
        fmt.Fprintf(w,"Web開発開始!!!")
	})

	fmt.Println("http://localhost:8080で起動中...")
	http.ListenAndServe(":8080",nil)
}