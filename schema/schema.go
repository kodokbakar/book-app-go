package schema

import (
	"github.com/graphql-go/graphql"
	"github.com/kodokbakar/book-app/models"
)

var Schema *graphql.Schema

var bookType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Book",
	Fields: graphql.Fields{
		"id": &graphql.Fields{
			Type: graphql.int,
		},
		"title": &graphql.Fields{
			Type: graphql.String,
		},
		"author": &graphql.Fields{
			Type: graphql.String,
		},
		"publishedYear": &graphql.Fields{
			Type: graphql.Int,
		},
	},
})

var RootQuery = graphql.NewObject(graphql.ObjectConfig{
	Name: "RootQuery",
	Fields: graphql.Fields{
		"books": &graphql.Field{
			Type:graphql.NewList(bookType),
			Resolve: handlers.GetBooks,
		},
		"book": &graphql.Field{
			Type: bookType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.Int,
				},
			},
			Resolve: handlers.GetBook,
		},
	},
})

var RootMutation = graphql.NewObject(graphql.ObjectConfig{
	Name: "Mutation",
	Fields: graphql.Fields{
		"createBook": &graphql.Field{
			Type: bookType,
			Args: graphql.FieldConfigArgument{
				"title": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"author": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"publishedYear": &graphql.ArgumentConfig{
					Type: graphql.Int,
				},
				},
				Resolve: handlers.CreateBook,
			},
			"updateBook": &graphql.Field{
				Type: bookType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{
						Type: graphql.Int,
					},
					"title": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"author": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"publishedYear": &graphql.ArgumentConfig{
						Type: graphql.Int,
					},
				},
				Resolve: handlers.UpdateBook,
			},
			"deleteBook": &graphql.Field{
				Type: bookType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{
						Type: graphql.Int,
					},
				},
				Resolve: handlers.DeleteBook,
			},
		},
	})

	func init() {
		Schema, _ = graphql.NewSchema(graphql.SchemaConfig{
			Query:	RootQuery,
			Mutation: RootMutation,
		})
	}