package rest

import (
	"core-manager-api/internal/provider"
	"core-manager-api/internal/service"
	"core-manager-api/model"
	"core-manager-api/model/constant"
	"core-manager-api/util"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Rest struct {
	log       provider.ILogger
	service   service.Service
	validator *validator.Validate
}

func NewRest(log provider.ILogger, svc service.Service) *Rest {
	return &Rest{
		log:       log,
		service:   svc,
		validator: validator.New(),
	}
}

func (rs *Rest) CreateServer(address string) (*http.Server, error) {
	gin.SetMode(util.Configuration.Server.Mode)

	r := gin.New()
	r.Use(rs.corsMiddleware())
	r.Use(rs.requestLoggingMiddleware())
	r.Use(gin.Recovery())

	rs.registerRoutes(r)

	return &http.Server{
		Addr:    address,
		Handler: r,
	}, nil
}

func (rs *Rest) registerRoutes(router *gin.Engine) {
	router.GET("/ping", rs.ping)

	v1 := router.Group("/api/v1")
	{
		accounts := v1.Group("/accounts")
		{
			accounts.POST("", rs.CreateAccount)
			accounts.GET("", rs.ListAccounts)
			accounts.GET("/:id", rs.GetAccount)
			accounts.PUT("/:id", rs.UpdateAccount)
			accounts.DELETE("/:id", rs.DeleteAccount)
		}

		contacts := v1.Group("/contacts")
		{
			contacts.POST("", rs.CreateContact)
			contacts.GET("", rs.ListContacts)
			contacts.GET("/:id", rs.GetContact)
			contacts.PUT("/:id", rs.UpdateContact)
			contacts.DELETE("/:id", rs.DeleteContact)
			contacts.GET("/:id/tags", rs.ListContactTags)
			contacts.POST("/:id/tags", rs.AssignTagToContact)
			contacts.DELETE("/:id/tags/:tagId", rs.UnassignTagFromContact)
		}

		tags := v1.Group("/tags")
		{
			tags.POST("", rs.CreateTag)
			tags.GET("", rs.ListTags)
			tags.GET("/:id", rs.GetTag)
			tags.PUT("/:id", rs.UpdateTag)
			tags.DELETE("/:id", rs.DeleteTag)
		}

		segments := v1.Group("/segments")
		{
			segments.POST("", rs.CreateSegment)
			segments.GET("", rs.ListSegments)
			segments.GET("/:id", rs.GetSegment)
			segments.PUT("/:id", rs.UpdateSegment)
			segments.DELETE("/:id", rs.DeleteSegment)
			segments.POST("/preview", rs.PreviewSegment)
		}
	}
}

func (rs *Rest) ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"time":    time.Now().UTC(),
	})
}

// ===== Middleware =====

func (rs *Rest) requestLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rs.log.Infofctx(provider.AppLog, c.Request.Context(), "HTTP %s %s - client_ip=%s", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
		rs.log.Infofctx(provider.AppLog, c.Request.Context(), "HTTP %s %s - status=%d", c.Request.Method, c.Request.URL.Path, c.Writer.Status())
	}
}

func (rs *Rest) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Authorization, Content-Type")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}

// ===== Helpers =====

func (rs *Rest) bindAndValidate(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		rs.errorResponse(c, http.StatusBadRequest, constant.ValidationError, "Invalid JSON format")
		return err
	}
	if err := rs.validator.Struct(obj); err != nil {
		rs.errorResponse(c, http.StatusBadRequest, constant.ValidationError, fmt.Sprintf("Validation error: %v", err))
		return err
	}
	return nil
}

func (rs *Rest) handleServiceError(c *gin.Context, err error) {
	status, resp := mapError(err)
	c.JSON(status, resp)
}

func (rs *Rest) errorResponse(c *gin.Context, status int, code, message string) {
	c.JSON(status, model.ApiResponse{
		Status: false,
		Error: &model.Error{
			Code:    code,
			Message: message,
		},
	})
}

func (rs *Rest) successResponse(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, model.ApiResponse{
		Status:  true,
		Message: message,
		Data:    data,
	})
}
