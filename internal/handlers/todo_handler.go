package handlers

import (
	"net/http"
	"strconv"
	"todo_api/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateToDoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

type UpdateToDoInput struct {
	Title 		*string `json:"title"`
	Completed 	*bool `json:"completed"`
}

func CreateToDoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return  func (c *gin.Context)  {

		userIDInterface , exists := c.Get("user_id")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "user_id not found in context"})
			return 
		}

		userID := userIDInterface.(string)		

		var input CreateToDoInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error" : err.Error(),

			})
			return  
		}

		todo , err := repository.CreateToDo(pool, input.Title, input.Completed, userID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error" : err.Error(),
			})
		}

		c.JSON(http.StatusCreated,todo)
	}
}

func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context){
		userIDInterface , exists := c.Get("user_id")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "user_id not found in context"})
			return 
		}

		userID := userIDInterface.(string)	

		todos , err := repository.GetAllTodos(pool,userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return 
		}

		c.JSON(http.StatusOK,todos)
	}
}


func GetToDoByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {

	return  func(c *gin.Context) {

		userIDInterface , exists := c.Get("user_id")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "user_id not found in context"})
			return 
		}

		userID := userIDInterface.(string)	

		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return 
		}

		todo, err := repository.GetToDoByID(pool,id,userID)

		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		}

		c.JSON(http.StatusOK, todo)

	}

}


func UpdateToDoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return	func (c *gin.Context)  {

		userIDInterface , exists := c.Get("user_id")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "user_id not found in context"})
			return 
		}

		userID := userIDInterface.(string)	

		idStr := c.Param("id")

		id , err :=  strconv.Atoi(idStr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error" : "Invalid todo ID"})

		}

		var input UpdateToDoInput

		if err := c.ShouldBindBodyWithJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
			return 
		}

		if input.Title == nil && input.Completed == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "At least one field(title or completed) must be provided"})
			return 
		}

		existing , err := repository.GetToDoByID(pool,id,userID)

		if err != nil {
			if err == pgx.ErrNoRows{
				c.JSON(http.StatusNotFound,gin.H{"error": "Todo not Found"})
				return 
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return 
		
		}
		title := existing.Title
		if input.Title != nil {
			title = *input.Title
			
		}

		completed := existing.Completed
		 
		if input.Completed != nil {
			completed = *input.Completed
			
		}

		todo, err := repository.UpdateToDo(pool, id, title, completed,userID)

		if err != nil {

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return 
		
		}

		c.JSON(http.StatusOK, todo)



	}

}


func DeletedToDoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return  func (c *gin.Context)  {

		userIDInterface , exists := c.Get("user_id")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error" : "user_id not found in context"})
			return 
		}

		userID := userIDInterface.(string)	
		idStr := c.Param("id")
		id , err := strconv.Atoi(idStr)

		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"error" : "Invaild todo ID"})
		}

		err = repository.DeletedToDo(pool, id, userID)
		if err != nil {
			if err.Error() == "todo with id " + idStr + " not found" {
				c.JSON(http.StatusNotFound, gin.H{"error" : "Todo not found"})
				return 
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			 
		}

		c.JSON(http.StatusOK,gin.H{"message":"ToDo deleted successfully"})

	}
}