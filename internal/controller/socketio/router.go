package socketio

import (
	"github.com/kshart/letsgo-28112026/config"
	"github.com/kshart/letsgo-28112026/pkg/logger"
	"github.com/zishang520/socket.io/servers/socket/v3"
	io "github.com/zishang520/socket.io/servers/socket/v3"
)

func NewRouter(server *socket.Server, cfg *config.Config, l logger.Interface) {
	server.On("connection", func(clients ...any) {
		l.Info("socketio on connection")
		if len(clients) == 0 {
			return
		}
		client, ok := clients[0].(*io.Socket)
		if !ok {
			return
		}

		addedUser := false

		client.On("add user", func(args ...any) {
			if addedUser || len(args) == 0 {
				return
			}

			username, ok := args[0].(string)
			if !ok {
				return
			}

			// Store username in socket data
			client.SetData(username)
			addedUser = true

			client.Emit("login")

			// Broadcast that a new user has joined
			client.Broadcast().Emit("user joined", map[string]any{
				"username": username,
			})
		})

		// When the client emits 'new message', broadcast it to others
		client.On("new message", func(args ...any) {
			if addedUser || len(args) == 0 {
				return
			}
			client.Broadcast().Emit("new message", map[string]any{
				"username": client.Data(),
				"message":  args[0],
			})
		})

		// When the client emits 'typing', broadcast to others
		client.On("typing", func(args ...any) {
			client.Broadcast().Emit("typing", map[string]any{
				"username": client.Data(),
			})
		})

		// When the user disconnects
		client.On("disconnect", func(args ...any) {
			l.Info("socketio on disconnect")
			if addedUser {
				// current := atomic.AddInt64(&numUsers, -1)
				// client.Broadcast().Emit("user left", map[string]any{
				// 	"username": client.Data(),
				// 	"numUsers": current,
				// })
			}
		})
	})
}
