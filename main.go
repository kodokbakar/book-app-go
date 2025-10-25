package main

import (
	"fmt"
	"net/http"
	"github.com/graphql-go/graphql"
	"github.com/kodokbakar/book-app/config"
	"github.com/kodokbakar/book-app/models"
	"github.com/kodokbakar/book-app/schema"
	"github.com/kodokbakar/book-app/utils"
)
func main() {
	config, err := config.LoadConfig()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = utils.ConnectDB(config)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer utils.DB.Close()
	err = models.Migrate(utils.DB)
	if err != nil {
		fmt.Println(err)
		return
	}
	http.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		params := graphql.Params{
			Schema: schema.Schema,
			Request: r,
			Context: context.Background(),
			OperationName: r.URL.Query().Get("query"),
		}
		result := graphql.Do(params)
		if result.HasErrors() {
			if result.HasErrors() {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(fmt.Sprintf("Error: %s", result.Errors)))
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write(result.Data)
		}
	})
	fmt.Println("Server listening on http://localhost:8080/graphql")
	http.ListenAndServe(":8080", nil)
}