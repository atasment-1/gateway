package main

import (
	"fmt"
	"net/http"
	"os"
	"weather-project/proto/weather"

	"github.com/gin-gonic/gin"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if os.Getenv("GIN_MODE") != "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	conn, err := grpc.Dial(
		os.Getenv("WEATHER_SERVICE_ADDR"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to connect to weather service", zap.Error(err))
	}
	defer conn.Close()

	weatherClient := weather.NewWeatherServiceClient(conn)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/weather/current", func(c *gin.Context) {
		lat := c.Query("lat")
		lon := c.Query("lon")

		resp, err := weatherClient.GetCurrentWeather(c.Request.Context(), &weather.WeatherRequest{
			Latitude:  parseFloat(lat),
			Longitude: parseFloat(lon),
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"temperature":    resp.Temperature,
			"wind_speed":     resp.WindSpeed,
			"wind_direction": resp.WindDirection,
		})
	})

	r.GET("/weather/history", func(c *gin.Context) {
		lat := c.Query("lat")
		lon := c.Query("lon")

		resp, err := weatherClient.GetWeatherHistory(c.Request.Context(), &weather.WeatherRequest{
			Latitude:  parseFloat(lat),
			Longitude: parseFloat(lon),
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"history": resp.History})
	})

	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}
	logger.Info("Starting gateway server", zap.String("port", port))
	r.Run(":" + port)
}

func parseFloat(s string) float32 {
	var f float32
	_, _ = fmt.Sscanf(s, "%f", &f)
	return f
}
