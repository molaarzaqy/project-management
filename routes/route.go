package routes

import (
	"log"

	"github.com/MaulanaBarzaqi/project-management/config"
	"github.com/MaulanaBarzaqi/project-management/controllers"
	_ "github.com/MaulanaBarzaqi/project-management/docs"
	"github.com/MaulanaBarzaqi/project-management/middleware"
	"github.com/MaulanaBarzaqi/project-management/utils"
	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"
)

func Setup(
	app *fiber.App, 
	uc *controllers.UserController,
	bc *controllers.BoardController,
	lc *controllers.ListController,
	cc *controllers.CardController,
	cmc *controllers.CommentController,
	) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	} 
	app.Post("/api/v1/auth/register", uc.Register)
	app.Post("/api/v1/auth/login", uc.Login)
	app.Get("/v1/swagger/*", swagger.HandlerDefault)

	// protected routes
	api := app.Group("/api/v1", jwtware.New(jwtware.Config{
		SigningKey: []byte(config.AppConfig.JWTSecret),
		ContextKey: "user",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return utils.Unauthorized(c,"error unauthorized", err.Error())
		},
	}))
	// user
	userGroup := api.Group("/users")
	userGroup.Get("/", middleware.RoleMiddleware("admin"), uc.GetUsers)
	userGroup.Get("/page",middleware.RoleMiddleware("admin") , uc.GetUserPagination)
	userGroup.Get("/:id", uc.GetUser)
	userGroup.Post("/", middleware.RoleMiddleware("admin"), uc.CreateUser)
	userGroup.Put("/:id",middleware.RoleMiddlewareWithException("admin") ,uc.UpdateUser)
	userGroup.Delete("/:id",middleware.RoleMiddleware("admin"), uc.DeleteUser)
	// board
	boardGroup := api.Group("/boards")
	boardGroup.Post("/", bc.CreateBoard)
	boardGroup.Post("/all", middleware.RoleMiddleware("admin"), bc.GetBoards)
	boardGroup.Get("/", middleware.RoleMiddleware("admin"), bc.GetBoardsPaginate)
	boardGroup.Get("/my", bc.GetMyBoardPaginate)
	boardGroup.Get("/:id", bc.GetDetail)
	boardGroup.Put("/:id", bc.UpdateBoard)
	boardGroup.Delete("/:id", bc.DeleteBoard)
	boardGroup.Post("/:id/members", bc.AddBoardMembers)
	boardGroup.Delete("/:id/members", bc.RemoveBoardMembers)
	boardGroup.Get("/:id/members", bc.GetBoardMembers)
	boardGroup.Get("/:board_id/lists",lc.GetListOnBoard)
	boardGroup.Put("/:board_id/positions", lc.UpdateListPositions)
	// list
	listGroup := api.Group("/lists")
	listGroup.Post("/", lc.CreateList)
	listGroup.Put("/:id", lc.UpdateList)
	listGroup.Delete("/:id", lc.DeleteList)
	// nested under lists
	listsGroup := api.Group("/lists")
	listsGroup.Get("/:list_id/cards", cc.GetListCard)
	listsGroup.Put("/:list_id/positions", cc.UpdateCardPositions)
	// card
	cardGroup := api.Group("/cards")
	cardGroup.Post("/", cc.CreateCard)
	cardGroup.Put("/:id", cc.UpdateCard)
	cardGroup.Get("/:id", cc.GetCardDetail)
	cardGroup.Delete("/:id", cc.DeleteCard)
	cardGroup.Post("/:id/labels", cc.AddCardLabel)
	cardGroup.Delete("/:id/labels", cc.RemoveCardLabel)
	cardGroup.Post("/:id/attachments", cc.UploadAttachment)
	cardGroup.Delete("/:id/attachments", cc.RemoveCardAssignee)
	cardGroup.Delete("/:card_id/attachments/:attachment_id", cc.DeleteAttachment)
	// nested under cards
	cardsGroup := api.Group("/cards")
	cardsGroup.Get("/:card_id/comments", cmc.GetCardComments)
	// comment
	commentGroup := api.Group("/comments")
	commentGroup.Post("/", cmc.CreateComment)
	commentGroup.Put("/:id", cmc.UpdateComment)
	commentGroup.Delete("/:id", cmc.DeleteComment)
}