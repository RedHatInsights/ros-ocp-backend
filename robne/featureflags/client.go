package featureflags

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Unleash/unleash-go-sdk/v5"
	"github.com/redhatinsights/ros-ocp-backend/internal/logging"
	"github.com/redhatinsights/ros-ocp-backend/robne/config"
	"github.com/sirupsen/logrus"
)

var log *logrus.Entry = logging.GetLogger()
var cfg = config.GetConfig()

func Init() error {
	err := unleash.Initialize(
		unleash.WithAppName(cfg.ServiceName),
		unleash.WithUrl(cfg.UnleashFullURL),
		unleash.WithCustomHeaders(http.Header{
			"Authorization": {cfg.UnleashClientAccessToken},
		}),
		unleash.WithRefreshInterval(15*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to initialize Unleash client: %w", err)
	}

	ready := make(chan struct{})
	go func() {
		unleash.WaitForReady()
		close(ready)
	}()
	select {
	case <-ready:
	case <-time.After(10 * time.Second):
		log.Warn("Unleash client not ready within 10s; flag checks may default to disabled")
	}

	log.Info("Unleash client initialized for robne")
	return nil
}
