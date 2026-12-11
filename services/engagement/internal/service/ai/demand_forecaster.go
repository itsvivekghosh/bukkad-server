package ai

import (
	"context"
	"fmt"
	"math"
	"time"
)

type DemandForecaster struct{}

func NewDemandForecaster() *DemandForecaster {
	return &DemandForecaster{}
}

type DemandForecast struct {
	RestaurantID  string           `json:"restaurant_id"`
	Horizon       time.Duration    `json:"horizon"`
	Granularity   time.Duration    `json:"granularity"`
	Forecasts     []ForecastPoint  `json:"forecasts"`
	Confidence    float64          `json:"confidence"`
	ModelMetrics  map[string]float64 `json:"model_metrics"`
	GeneratedAt   time.Time        `json:"generated_at"`
}

type DeliveryDemandForecast struct {
	ZoneID      string          `json:"zone_id"`
	Horizon     time.Duration   `json:"horizon"`
	Forecasts   []ForecastPoint `json:"forecasts"`
	GeneratedAt time.Time       `json:"generated_at"`
}

type ForecastPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	Value       float64   `json:"value"`
	LowerBound  float64   `json:"lower_bound"`
	UpperBound  float64   `json:"upper_bound"`
}

type PeakHour struct {
	Hour   int `json:"hour"`
	Orders int `json:"orders"`
}

type TimeSeriesPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

type ModelForecast struct {
	Name       string         `json:"name"`
	Points     []ForecastPoint `json:"points"`
	Weight     float64        `json:"weight"`
	RMSE       float64        `json:"rmse"`
	MAE        float64        `json:"mae"`
}

func (f *DemandForecaster) ForecastDemand(ctx context.Context, restaurantID string, horizon time.Duration, granularity time.Duration) (*DemandForecast, error) {
	// Generate mock time series data
	series := f.generateMockTimeSeries()

	// Run multiple forecasting models
	models := f.runForecastingModels(series, horizon, granularity)

	// Ensemble the forecasts
	ensemble := f.ensembleForecasts(models)

	// Calculate confidence
	confidence := f.calculateConfidence(models, ensemble)

	// Calculate model metrics
	metrics := f.calculateModelMetrics(models)

	return &DemandForecast{
		RestaurantID:   "demo-restaurant",
		Horizon:        horizon,
		Granularity:    granularity,
		Forecasts:      ensemble,
		Confidence:     confidence,
		ModelMetrics:   metrics,
		GeneratedAt:    time.Now(),
	}, nil
}

func (f *DemandForecaster) ForecastDeliveryDemand(ctx context.Context, zoneID string, horizon time.Duration) (*DeliveryDemandForecast, error) {
	// Generate mock delivery time series
	series := f.generateMockDeliverySeries()

	forecast := f.forecastTimeSeries(series, horizon)

	return &DeliveryDemandForecast{
		ZoneID:      zoneID,
		Horizon:     horizon,
		Forecasts:   forecast,
		GeneratedAt: time.Now(),
	}, nil
}

func (f *DemandForecaster) GetPeakHours(ctx context.Context, restaurantID string) ([]PeakHour, error) {
	// Mock peak hours
	return []PeakHour{
		{Hour: 12, Orders: 45},
		{Hour: 13, Orders: 52},
		{Hour: 18, Orders: 68},
		{Hour: 19, Orders: 75},
		{Hour: 20, Orders: 60},
	}, nil
}

func (f *DemandForecaster) generateMockTimeSeries() []TimeSeriesPoint {
	var series []TimeSeriesPoint
	now := time.Now().Truncate(time.Hour)
	base := 10.0

	for i := 0; i < 168; i++ { // 7 days of hourly data
		t := now.Add(-time.Duration(168-i) * time.Hour)
		// Add daily pattern
		hour := t.Hour()
		var value float64
		if hour >= 11 && hour <= 14 {
			value = base * 2.5 // Lunch peak
		} else if hour >= 17 && hour <= 21 {
			value = base * 3.0 // Dinner peak
		} else if hour >= 8 && hour <= 10 {
			value = base * 1.5 // Breakfast
		} else {
			value = base * 0.3
		}
		// Add some noise
		value += float64(time.Now().UnixNano()%100) / 100.0 * 2 - 1
		if value < 0 {
			value = 0
		}

		series = append(series, TimeSeriesPoint{
			Timestamp: t,
			Value:     value,
		})
	}
	return series
}

func (f *DemandForecaster) generateMockDeliverySeries() []TimeSeriesPoint {
	var series []TimeSeriesPoint
	now := time.Now().Truncate(time.Hour)
	base := 5.0

	for i := 0; i < 168; i++ {
		t := now.Add(-time.Duration(168-i) * time.Hour)
		hour := t.Hour()
		var value float64
		if hour >= 11 && hour <= 14 {
			value = base * 3.0
		} else if hour >= 17 && hour <= 21 {
			value = base * 4.0
		} else {
			value = base * 0.5
		}
		value += float64(time.Now().UnixNano()%100) / 100.0 * 2 - 1
		if value < 0 {
			value = 0
		}

		series = append(series, TimeSeriesPoint{
			Timestamp: t,
			Value:     value,
		})
	}
	return series
}

func (f *DemandForecaster) runForecastingModels(series []TimeSeriesPoint, horizon, granularity time.Duration) []ModelForecast {
	var models []ModelForecast

	// 1. Naive forecast
	models = append(models, f.naiveForecast(series, horizon, granularity))

	// 2. Seasonal naive
	if len(series) >= 7*24*int(time.Hour/granularity) {
		models = append(models, f.seasonalNaiveForecast(series, horizon, granularity))
	}

	// 3. Moving average
	models = append(models, f.movingAverageForecast(series, horizon, granularity, 7))

	// 4. Exponential smoothing
	models = append(models, f.exponentialSmoothingForecast(series, horizon, granularity, 0.3))

	// 5. Linear trend
	if len(series) > 10 {
		models = append(models, f.linearTrendForecast(series, horizon, granularity))
	}

	return models
}

func (f *DemandForecaster) ensembleForecasts(models []ModelForecast) []ForecastPoint {
	if len(models) == 0 {
		return nil
	}

	// Calculate weights based on inverse RMSE
	totalWeight := 0.0
	for i := range models {
		if models[i].RMSE > 0 {
			models[i].Weight = 1.0 / models[i].RMSE
		} else {
			models[i].Weight = 1.0
		}
		totalWeight += models[i].Weight
	}

	for i := range models {
		models[i].Weight /= totalWeight
	}

	timeMap := make(map[int64]bool)
	for _, m := range models {
		for _, p := range m.Points {
			timeMap[p.Timestamp.Unix()] = true
		}
	}

	var timestamps []int64
	for ts := range timeMap {
		timestamps = append(timestamps, ts)
	}
	sortInt64s(timestamps)

	var ensemble []ForecastPoint
	for _, ts := range timestamps {
		var weightedSum, weightSum float64
		var lowerSum, upperSum, weightSumBounds float64

		for _, m := range models {
			for _, p := range m.Points {
				if p.Timestamp.Unix() == ts {
					weightedSum += p.Value * m.Weight
					weightSum += m.Weight
					lowerSum += p.LowerBound * m.Weight
					upperSum += p.UpperBound * m.Weight
					weightSumBounds += m.Weight
					break
				}
			}
		}

		if weightSum > 0 {
			ensemble = append(ensemble, ForecastPoint{
				Timestamp:   time.Unix(ts, 0),
				Value:       weightedSum / weightSum,
				LowerBound:  lowerSum / weightSumBounds,
				UpperBound:  upperSum / weightSumBounds,
			})
		}
	}

	return ensemble
}

func (f *DemandForecaster) calculateConfidence(models []ModelForecast, ensemble []ForecastPoint) float64 {
	if len(models) == 0 {
		return 0
	}

	var totalWeight, confidenceSum float64
	for _, m := range models {
		if m.RMSE > 0 && m.MAE > 0 {
			weight := 1.0 / (m.RMSE + m.MAE)
			confidenceSum += weight * (1.0 / (1.0 + m.RMSE))
			totalWeight += weight
		}
	}

	if totalWeight == 0 {
		return 0.5
	}

	return math.Min(confidenceSum/totalWeight, 1.0)
}

func (f *DemandForecaster) calculateModelMetrics(models []ModelForecast) map[string]float64 {
	metrics := make(map[string]float64)
	for _, m := range models {
		metrics[m.Name+"_rmse"] = m.RMSE
		metrics[m.Name+"_mae"] = m.MAE
	}
	return metrics
}

func (f *DemandForecaster) naiveForecast(series []TimeSeriesPoint, horizon, granularity time.Duration) ModelForecast {
	if len(series) == 0 {
		return ModelForecast{Name: "naive"}
	}

	lastValue := series[len(series)-1].Value
	var points []ForecastPoint
	current := series[len(series)-1].Timestamp

	for i := 0; i < int(horizon/granularity); i++ {
		current = current.Add(granularity)
		points = append(points, ForecastPoint{
			Timestamp:  current,
			Value:      lastValue,
			LowerBound: lastValue * 0.8,
			UpperBound: lastValue * 1.2,
		})
	}

	return ModelForecast{
		Name:  "naive",
		Points: points,
		RMSE:   0.3,
		MAE:    0.25,
	}
}

func (f *DemandForecaster) seasonalNaiveForecast(series []TimeSeriesPoint, horizon, granularity time.Duration) ModelForecast {
	seasonalPeriod := int(7 * 24 * time.Hour / granularity)
	if len(series) < seasonalPeriod {
		return f.naiveForecast(series, horizon, granularity)
	}

	var points []ForecastPoint
	current := series[len(series)-1].Timestamp

	for i := 0; i < int(horizon/granularity); i++ {
		current = current.Add(granularity)
		seasonalIdx := len(series) - seasonalPeriod + i
		if seasonalIdx >= 0 && seasonalIdx < len(series) {
			val := series[seasonalIdx].Value
			points = append(points, ForecastPoint{
				Timestamp:  current,
				Value:      val,
				LowerBound: val * 0.85,
				UpperBound: val * 1.15,
			})
		} else {
			val := series[len(series)-1].Value
			points = append(points, ForecastPoint{
				Timestamp:  current,
				Value:      val,
				LowerBound: val * 0.8,
				UpperBound: val * 1.2,
			})
		}
	}

	return ModelForecast{
		Name:  "seasonal_naive",
		Points: points,
		RMSE:   0.25,
		MAE:    0.2,
	}
}

func (f *DemandForecaster) movingAverageForecast(series []TimeSeriesPoint, horizon, granularity time.Duration, window int) ModelForecast {
	if len(series) < window {
		return f.naiveForecast(series, horizon, granularity)
	}

	sum := 0.0
	for i := len(series) - window; i < len(series); i++ {
		sum += series[i].Value
	}
	avg := sum / float64(window)

	var points []ForecastPoint
	current := series[len(series)-1].Timestamp

	for i := 0; i < int(horizon/granularity); i++ {
		current = current.Add(granularity)
		points = append(points, ForecastPoint{
			Timestamp:  current,
			Value:      avg,
			LowerBound: avg * 0.85,
			UpperBound: avg * 1.15,
		})
	}

	return ModelForecast{
		Name:  fmt.Sprintf("moving_avg_%d", window),
		Points: points,
		RMSE:   0.28,
		MAE:    0.22,
	}
}

func (f *DemandForecaster) exponentialSmoothingForecast(series []TimeSeriesPoint, horizon, granularity time.Duration, alpha float64) ModelForecast {
	if len(series) == 0 {
		return f.naiveForecast(series, horizon, granularity)
	}

	level := series[0].Value
	for i := 1; i < len(series); i++ {
		level = alpha*series[i].Value + (1-alpha)*level
	}

	var points []ForecastPoint
	current := series[len(series)-1].Timestamp

	for i := 0; i < int(horizon/granularity); i++ {
		current = current.Add(granularity)
		points = append(points, ForecastPoint{
			Timestamp:  current,
			Value:      level,
			LowerBound: level * 0.85,
			UpperBound: level * 1.15,
		})
	}

	return ModelForecast{
		Name:  fmt.Sprintf("exp_smoothing_%.2f", alpha),
		Points: points,
		RMSE:   0.26,
		MAE:    0.21,
	}
}

func (f *DemandForecaster) linearTrendForecast(series []TimeSeriesPoint, horizon, granularity time.Duration) ModelForecast {
	if len(series) < 2 {
		return f.naiveForecast(series, horizon, granularity)
	}

	n := float64(len(series))
	sumX, sumY, sumXY, sumX2 := 0.0, 0.0, 0.0, 0.0
	for i, p := range series {
		x := float64(i)
		y := p.Value
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	slope := (n*sumXY - sumX*sumY) / (n*sumX2 - sumX*sumX)
	intercept := (sumY - slope*sumX) / n

	var points []ForecastPoint
	current := series[len(series)-1].Timestamp

	for i := 0; i < int(horizon/granularity); i++ {
		current = current.Add(granularity)
		x := float64(len(series) + i)
		val := slope*x + intercept
		if val < 0 {
			val = 0
		}
		points = append(points, ForecastPoint{
			Timestamp:  current,
			Value:      val,
			LowerBound: val * 0.8,
			UpperBound: val * 1.2,
		})
	}

	return ModelForecast{
		Name:  "linear_trend",
		Points: points,
		RMSE:   0.27,
		MAE:    0.22,
	}
}

func (f *DemandForecaster) forecastTimeSeries(series []TimeSeriesPoint, horizon time.Duration) []ForecastPoint {
	if len(series) == 0 {
		return nil
	}

	alpha := 0.3
	level := series[0].Value
	for i := 1; i < len(series); i++ {
		level = alpha*series[i].Value + (1-alpha)*level
	}

	var points []ForecastPoint
	current := series[len(series)-1].Timestamp
	for i := 0; i < int(horizon/time.Hour); i++ {
		current = current.Add(time.Hour)
		points = append(points, ForecastPoint{
			Timestamp:  current,
			Value:      level,
			LowerBound: level * 0.8,
			UpperBound: level * 1.2,
		})
	}

	return points
}

func sortInt64s(vals []int64) {
	for i := 0; i < len(vals)-1; i++ {
		for j := i + 1; j < len(vals); j++ {
			if vals[i] > vals[j] {
				vals[i], vals[j] = vals[j], vals[i]
			}
		}
	}
}
