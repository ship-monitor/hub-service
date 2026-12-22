package sensor

import (
	"context"
	"fmt"
	"os"

	"github.com/ship-monitor/hub-service/internal/config"
	"github.com/ship-monitor/hub-service/internal/types"
	"github.com/ship-monitor/hub-service/pkg/sensor/driver"
	"go.uber.org/zap"
)

type Repo struct {
	logger *zap.Logger
	config *config.Config
	driver *driver.Driver
}

func New(
	logger *zap.Logger,
	config *config.Config,
	driver *driver.Driver,
) *Repo {
	return &Repo{
		logger: logger.Named("Repositories.Sensor"),
		config: config,
		driver: driver,
	}
}

func (r *Repo) GetSensors(ctx context.Context) ([]types.Sensor, error) {
	entries, err := os.ReadDir(r.config.DeviceDir)
	if err != nil {
		return nil, fmt.Errorf("read entries: %w", err)
	}

	ids, err := r.driver.List()
	if err != nil {
		return nil, fmt.Errorf("driver: list devices: %w", err)
	}

	sensors := make([]types.Sensor, 0, len(entries))

	for _, id := range ids {
		dev, err := r.ReadInfo(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("read sensor: %w", err)
		}

		sensors = append(sensors, *dev)
	}

	return sensors, nil
}
func (r *Repo) ReadInfo(ctx context.Context, id driver.DeviceID) (*types.Sensor, error) {
	sDriver, err := r.driver.GetDevice(id)
	if err != nil {
		return nil, fmt.Errorf("new driver: %w", err)
	}

	var sensor types.Sensor

	sensor.ID = id

	sensor.Manufacturer, err = sDriver.Manufacturer()
	if err != nil {
		return nil, fmt.Errorf("get manufacturer: %w", err)
	}

	sensor.Model, err = sDriver.Model()
	if err != nil {
		return nil, fmt.Errorf("get model: %w", err)
	}

	sensor.Revision, err = sDriver.Revision()
	if err != nil {
		return nil, fmt.Errorf("get revision: %w", err)
	}

	sensor.Software, err = sDriver.Software()
	if err != nil {
		return nil, fmt.Errorf("get software: %w", err)
	}

	sensor.Name = "Sensor " + id.String()

	return &sensor, nil
}
