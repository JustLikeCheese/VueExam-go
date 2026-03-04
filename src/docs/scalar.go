package docs

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var ScalarDocsFiles gin.HandlerFunc = ginSwagger.WrapHandler(swaggerFiles.Handler)

func ScalarDocs(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, scalarHTML)
}

const scalarHTML = `<!doctype html>
<html>
<head>
    <title>VueExam API Documentation</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <style>
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <script 
        id="api-reference" 
        data-url="/api/doc.json"
        data-configuration='{
            "theme": "purple",
            "layout": "modern",
            "defaultHttpClient": {
                "targetKey": "go",
                "clientKey": "native"
            },
            "searchHotKey": "k"
        }'
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>`
