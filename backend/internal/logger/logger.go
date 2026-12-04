// newrelic service-> for looging, monitoring and observability provider [offer diff tools so we can instrument diff part of our app]
package logger

import{
	// Relic Go agent, the official library that sends data from your app to New Relic.
	"github.com/newrelic/go-agent/v3/newrelic"

}
// LoggerService manages New Relic integration and logger creation
type LoggerService struct{
	// storing it's instance in a struct
	// It starts with a lowercase letter, so it's private: only code inside the logger package can touch it directly.
	nrApp *newrelic.Application

}
// initialize a logger service  
// It creates a new logger service with New Relic integration 
func NewLoggerService(cfg *config.ObservabilityConfig) *LoggerService{
	service := &LoggerService{}//Create an empty service

	if cfg.NewRelic.LicenseKey == ""{
		fmt.Println("New Relic license key not provided, skipping initialization")
		return service //With no license key, it can't connect, so it returns the empty service
	}
	var configOptins []newrelic.ConfigOptions
	configOptions = append(configOptions,
		newrelic.ConfigAppName(cfg.ServiceName),
		newrelic.ConfigLicense(cfg.NewRelic.LicenseKey),
		newrelic.ConfigAppLogForwardingEnabled(cfg.NewRelic.AppLogForwardingEnabled),
		newrelic.ConfigDisributedTracerEnabled(cfg.NewRelic.DistributedTracingEnabled),
		
	)
	// Add debug logging only if explicitily enables
	if cfg.NewRelic.DebugLogging{
		configOptions = append(configOptions,newrelic.ConfigDebugLogger(os.Stdout))
	}
//Connect to New Relic
	app, err := newrelic.NewApplication(configOptions...)
	if err != nil {
		fmt.Printf("Failed to initialize New Relic: %v\n",err)
		return service
	}

	service.nrApp = app
	fmt.Printf("New Relic initialized for app: %s\n", cfc.ServiceName)
	return service
}

// graceful shutdown of app
// Shutdown(): close New Relic properly when the app stops
func (ls *LoggerService) Shutdown(){
	if ls.nrApp != nil {
		ls.nrApp.Shutdown(10*time.Second)
	}
}

func (ls *LoggerService) GetApplication() *newrelic.Application{
	return ls.nrApp
}

// NewLogger(): a quick way to make a logger
// NewLogger creates a new logger with specified level (backward compatability)
fuc NewLogger (level string, isProd bool) zerolog.Logger{
	return NewLoggerWithService(&config.ObservabilityConfig{
		Logging: config.LoggingConfig{
			Level: level,

		},
		Environment: func() string{
			if isProd{
				return "production"

			}return "development"
		}(),
	},nil)
}

// NewLoggerWithConfig creates a logger with full config (backward compatibility)
func NewLoggerWithConfig(cfg *config.ObservabilityConfig) zero.Logger{
	return NewLoggerWithService(cfg,nil)
}


 