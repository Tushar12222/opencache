package main

import (
	"log/slog"
	"strconv"

	"github.com/Tushar12222/opencache/api"
	"github.com/Tushar12222/opencache/logging"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/Tushar12222/opencache/utils"
)

func main() {
	stop := api.InitializeGlobalContext()
	defer stop()

	handler := logging.InitProductionLogger()
	defer handler.Shutdown()

	quicListener := ocp.InitializeQuicListener(":"+strconv.Itoa(api.ServerPort), nil)
	quicHandler := api.NewOCPHandler()
	api.StartCronJob(quicHandler.Service.Cache, api.GetGlobalContext(), utils.RemoveDeadKeysThread)

	serverErr := make(chan error, 1)

	go func() {
		slog.Info("Server running",
			slog.Int("port_number", api.ServerPort))
		serverErr <- ocp.ListenAndServe(quicListener, quicHandler, nil)
	}()

	api.ListenForInterrupt(serverErr)
	cancel := api.CleanUp(quicListener)
	defer cancel()
	slog.Info("Server shutdown successfully")
}
