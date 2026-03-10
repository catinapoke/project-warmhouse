package handlers

import (
	"math/rand/v2"
	"net/http"
	"time"

	"temperature-api/models"

	"github.com/gin-gonic/gin"
)

// TemperatureHandler handles temperature-related requests
type TemperatureHandler struct {
}

// NewTemperatureHandler creates a new TemperatureHandler
func NewTemperatureHandler() *TemperatureHandler {
	return &TemperatureHandler{}
}

// RegisterRoutes registers the sensor routes
func (h *TemperatureHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.Any("/temperature", h.GetTemperature)
	router.Any("/temperature/:sensor_id", h.GetTemperatureBySensorID)
}

// GetTemperature handles GET /temperature
func (h *TemperatureHandler) GetTemperature(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	var sensorID string
	switch location {
	case "Living Room":
		sensorID = "1"
	case "Bedroom":
		sensorID = "2"
	case "Kitchen":
		sensorID = "3"
	default:
		sensorID = "0"
	}

	data := models.TemperatureData{
		Value:       rand.Float64() * 100,
		Unit:        "C",
		Timestamp:   time.Now(),
		Location:    location,
		Status:      "OK",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Temperature data",
	}

	c.JSON(http.StatusOK, data)
}

// GetTemperatureBySensorID handles GET /temperature/:sensor_id
func (h *TemperatureHandler) GetTemperatureBySensorID(c *gin.Context) {
	sensorID := c.Param("sensor_id")
	if sensorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Sensor ID is required"})
		return
	}

	var location string
	switch sensorID {
	case "1":
		location = "Living Room"
	case "2":
		location = "Bedroom"
	case "3":
		location = "Kitchen"
	default:
		location = "Unknown"
	}

	data := models.TemperatureData{
		Value:       rand.Float64() * 100,
		Unit:        "C",
		Timestamp:   time.Now(),
		Location:    location,
		Status:      "OK",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Temperature data",
	}

	c.JSON(http.StatusOK, data)
}
