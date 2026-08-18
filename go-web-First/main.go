package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

//Animal構造体
type Animal struct{
	Name string `json:"name"`//jsonに変換は小文字
	Age  int    `json:"age"`
	Type bool   `json:"type"`   //true オス　false メス
}

var animals=[]Animal{
	{Name:"Dog",Age:5,Type:true},
	{Name:"Cat",Age:6,Type:false},
	{Name:"Pochi",Age:3,Type:true},
}

func main(){
//animalsがきたらHandleAnimalを呼び出す
  http.HandleFunc("/animals",handleAnimal)

 fmt.Println("http://localhost:8080で起動中...")
   
	http.ListenAndServe(":8080",nil)
}

func handleAnimal(w http.ResponseWriter, r *http.Request){
   w.Header().Set("Content-Type","application/json")

   //返す
   if r.Method ==http.MethodGet{
	json.NewEncoder(w).Encode(animals)
	return 
  }
  
  //受け取る
  if r.Method ==http.MethodPost{
     var newAnimal Animal

	json.NewDecoder(r.Body).Decode(&newAnimal)
	newAnimal.Name=strconv.Itoa(len(animals)+4)
	animals=append(animals,newAnimal)

//追加されたデータを返す
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newAnimal)
	return 
  }
	
}



