package main


import(
	"encoding/json"
	"fmt"
	"net/http"
)
type Task struct{//タスクの構造体
	ID int `json:"id"`//整数型int の変数IDをjsonにするときは小文字
	Title string `json:"title"` //文字列string の変数Titleをjsonにするときは小文字
	Done bool `json:"done"` //true/false //bool型 の変数Doneをjsonにするときは小文字

}

 var tasks =[]Task{ //varでグローバル変数にしてスライスでTaskの構造体を複数呼べるようにする
	
	{ID:1, Title:"Goの基礎を学ぶ",Done:true},
	{ID:2, Title:"Web Apiを作る",Done:false},

  }
func main(){
   // "tasks"にリクエストが来たらhandleTasks関数呼ぶようにする
	http.HandleFunc("/tasks",handleTasks)

	fmt.Println("サーバー起動中1:http://localhost:8080/tasks")
    
   //8080ポートでサーバー起動
	http.ListenAndServe(":8080",nil)


}
//リクエストを受け取ってレスポンスを返す関数
func handleTasks(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json")

  if r.Method ==http.MethodGet{
	json.NewEncoder(w).Encode(tasks)
	return 
  }
  if r.Method == http.MethodPost{
	var newTask Task
	json.NewDecoder(r.Body).Decode(&newTask)

	//IDを割り当ててポストに追加
	newTask.ID =len(tasks)+1
	tasks =append(tasks,newTask)

	//追加されたデータを返す
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
	return 
  }

}
