package main

import (
	"log"
	"os"

	"github.com/MaulanaBarzaqi/project-management/config"
	"github.com/MaulanaBarzaqi/project-management/controllers"
	"github.com/MaulanaBarzaqi/project-management/database/seed"
	_ "github.com/MaulanaBarzaqi/project-management/docs"
	"github.com/MaulanaBarzaqi/project-management/repositories"
	"github.com/MaulanaBarzaqi/project-management/routes"
	"github.com/MaulanaBarzaqi/project-management/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// @title Project Management API
// @version 1.0
// @description Ini adalah dokumentasi API untuk aplikasi Project Management.
// @termsOfService http://swagger.io/terms/

// @contact.name Support Team
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:3030
// @BasePath /
func main() {
	config.LoadEnv()
	config.ConnectDB()

	seed.SeedAdmin()
	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173, http://127.0.0.1:5173",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))
	app.Static("/files", "./uploads/attachments")
	// user setup
	userRepo := repositories.NewUserRepository(config.DB)
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)
	// board setup
	boardRepo := repositories.NewBoardRepository(config.DB)
	boardMemberRepo := repositories.NewBoardMemberRepository(config.DB)
	boardService := services.NewBoardService(boardRepo, userRepo, boardMemberRepo)
	boardController := controllers.NewBoardController(boardService)
    // list
	listPosRepo := repositories.NewListPositionRepository(config.DB)
	listRepo := repositories.NewListRepository(config.DB)
	listService := services.NewListService(listRepo, listPosRepo, boardRepo)
	listController := controllers.NewListController(listService)
	// label
	labelRepo := repositories.NewLabelRepository(config.DB)
	// card
	cardRepo := repositories.NewCardRepository(config.DB)
	cardService := services.NewCardService(cardRepo, listRepo, userRepo, labelRepo)
	// attachment
	attachmentRepo := repositories.NewAttachmentRepository(config.DB)
	attachmentService := services.NewAttachmentService(attachmentRepo, cardRepo, userRepo)
	// upload dir
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads/attachments"
	}
	cardController := controllers.NewCardController(cardService,attachmentService, uploadDir)
	// Comment
	commentRepo := repositories.NewCommentRepository(config.DB)
	commentService := services.NewCommentService(commentRepo, cardRepo, userRepo)
	commentController := controllers.NewCommentController(commentService)

	routes.Setup(
		app,
		userController, 
		boardController, 
		listController, 
		cardController,
		commentController,
	)

	port := config.AppConfig.AppPort
	log.Println("server is running on port :", port)
	log.Fatal(app.Listen(":" + port))
}