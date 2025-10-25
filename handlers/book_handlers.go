package handlers

import (
	"fmt"

	"github.com/graphql-go/graphql"
	"github.com/kodokbakar/book-app/models"
	"github.com/kodokbakar/book-app/utils"
)

func GetBooks(p graphql.ResolveParams) (interface{}, error) {
	var books []models.Book
	err := utils.DB.Find(&books).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch books: %w", err)
	}
	return books, nil
}

func GetBook(p graphql.ResolveParams) (interface{}, error) {
	id, ok := p.Args["id"].(int)
	if !ok {
		return nil, fmt.Errorf("invalid book ID")
	}
	var book models.Book
	err := utils.DB.First(&book, id).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch book: %w", err)
	}
	return book, nil
}

func CreateBook(p graphql.ResolveParams) (interface{}, error) {
	title, ok := p.Args["title"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid book title")
	}
	author, ok := p.Args["author"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid book author")
	}
	publishedYear, ok := p.Args["publishedYear"].(int)
	if !ok {
		return nil, fmt.Errorf("invalid book published year")
	}
	book := models.Book{
		Title:         title,
		Author:        author,
		PublishedYear: &publishedYear,
	}
	err := utils.DB.Create(&book).Error
	if err != nil {
		return nil, fmt.Errorf("failed to create book: %w", err)
	}
	return book, nil
}

func UpdateBook(p graphql.ResolveParams) (interface{}, error) {
	id, ok := p.Args["id"].(int)
	if !ok {
		return nil, fmt.Errorf("invalid book ID")
	}
	var book models.Book
	err := utils.DB.First(&book, id).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch book: %w", err)
	}
	title, ok := p.Args["title"].(string)
	if ok {
		book.Title = title
	}
	author, ok := p.Args["author"].(string)
	if ok {
		book.Author = author
	}
	publishedYear, ok := p.Args["publishedYear"].(int)
	if ok {
		book.PublishedYear = &publishedYear
	}
	err = utils.DB.Save(&book).Error
	if err != nil {
		return nil, fmt.Errorf("failed to update book: %w", err)
	}
	return book, nil
}

func DeleteBook(p graphql.ResolveParams) (interface{}, error) {
	id, ok := p.Args["id"].(int)
	if !ok {
		return nil, fmt.Errorf("invalid book ID")
	}
	var book models.Book
	err := utils.DB.First(&book, id).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch book:%w", err)
	}
	err = utils.DB.Delete(&book).Error
	if err != nil {
		return nil, fmt.Errorf("failed to delete book: %w", err)
	}
	return book, nil
}
