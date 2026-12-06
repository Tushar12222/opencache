package main

import (
	"log/slog"
	"strconv"

	"github.com/Tushar12222/opencache/api"
	"github.com/Tushar12222/opencache/logging"
	"github.com/Tushar12222/opencache/ocp"
)

func main() {
	stop := api.InitializeGlobalContext()
	defer stop()

	handler := logging.InitProductionLogger()
	defer handler.Shutdown()

	quicListener := ocp.InitializeQuicListener(":"+strconv.Itoa(ServerPort), nil)
	quicHandler := ocp.newOCPHandler()
	StartCronJob(quicHandler.Service.cache, GetGlobalContext(), removeDeadKeysThread)

	serverErr := make(chan error, 1)

	go func() {
		slog.Info("Server running",
			slog.Int("port_number", ServerPort))
		serverErr <- ListenAndServe(quicListener, quicHandler, nil)
	}()

	ListenForInterrupt(serverErr)
	cancel := CleanUp(quicListener)
	defer cancel()
	slog.Info("Server shutdown successfully")
}
