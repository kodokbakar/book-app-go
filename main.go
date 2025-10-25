package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/graphql-go/graphql"
	"github.com/kodokbakar/book-app/config"
	"github.com/kodokbakar/book-app/models"
	"github.com/kodokbakar/book-app/schema"
	"github.com/kodokbakar/book-app/utils"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = utils.ConnectDB(cfg)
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
		w.Header().Set("Content-Type", "application/json")

		var req struct {
			Query         string                 `json:"query"`
			Variables     map[string]interface{} `json:"variables"`
			OperationName string                 `json:"operationName"`
		}

		if r.Method == http.MethodGet {
			req.Query = r.URL.Query().Get("query")
			req.OperationName = r.URL.Query().Get("operationName")
			if v := r.URL.Query().Get("variables"); v != "" {
				_ = json.Unmarshal([]byte(v), &req.Variables)
			}
		} else if r.Method == http.MethodPost {
			defer r.Body.Close()
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"errors": []map[string]string{
						{"message": fmt.Sprintf("invalid request body: %v", err)},
					},
				})
				return
			}
		}

		params := graphql.Params{
			Schema:         schema.Schema,
			RequestString:  req.Query,
			VariableValues: req.Variables,
			OperationName:  req.OperationName,
			Context:        r.Context(),
		}

		result := graphql.Do(params)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(result)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	fmt.Printf("Server listening on http://localhost%s/graphql\n", addr)
	http.ListenAndServe(addr, nil)
}
