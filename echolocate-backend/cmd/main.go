package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	firebase "firebase.google.com/go"
	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
	"google.golang.org/api/option"

	"echolocate-backend-example/internal/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// -------------------------------------------------------------------------
	// 							Firebase / Auth								  //
	// -------------------------------------------------------------------------

	serviceAccountPath := os.Getenv("FIREBASE_SERVICE_ACCOUNT")
	if serviceAccountPath == "" {
		serviceAccountPath = "serviceAccount.json"
	}

	firebaseApp, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(serviceAccountPath))
	if err != nil {
		log.Fatalf("firebase.NewApp: %v", err)
	}

	authClient, err := firebaseApp.Auth(ctx)
	if err != nil {
		log.Fatalf("firebaseApp.Auth: %v", err)
	}

	authService := &models.AuthService{AuthClient: authClient}

	// -------------------------------------------------------------------------
	// 								Firestore								  //
	// -------------------------------------------------------------------------

	firestoreClient, err := firebaseApp.Firestore(ctx)
	if err != nil {
		log.Fatalf("firebaseApp.Firestore: %v", err)
	}
	defer firestoreClient.Close()

	// -------------------------------------------------------------------------
	// 									NATS								  //
	// -------------------------------------------------------------------------

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL // nats://127.0.0.1:4222
	}

	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),            // retry forever
		nats.ReconnectWait(2*time.Second), // wait 2s between attempts
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			log.Println("NATS reconnected")
		}),
	)
	if err != nil {
		log.Fatalf("nats.Connect: %v", err)
	}
	defer nc.Close()

	broker := &models.NatsBroker{Conn: nc}

	// -------------------------------------------------------------------------
	// 									Hub									  //
	// -------------------------------------------------------------------------

	hub := models.NewHub()
	go hub.CleanRoom(ctx)

	// -------------------------------------------------------------------------
	// 									Server								  //
	// -------------------------------------------------------------------------

	server := &models.Server{
		Auth:   authService,
		Broker: broker,
		Hub:    hub,
	}

	// -------------------------------------------------------------------------
	// 								HTTP Handling							  //
	// -------------------------------------------------------------------------

	mux := http.NewServeMux()

	// WebSocket endpoint: /ws?room=<roomID>
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		// Verify Firebase ID token supplied as a Bearer token.
		tokenStr := r.Header.Get("Authorization")
		if len(tokenStr) > 7 && tokenStr[:7] == "Bearer " {
			tokenStr = tokenStr[7:]
		}

		token, err := server.Auth.VerifyToken(r.Context(), tokenStr)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		roomID := r.URL.Query().Get("room")
		if roomID == "" {
			http.Error(w, "room query parameter required", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("websocket upgrade error: %v", err)
			return
		}

		client := &models.Client{
			UID:  token.UID,
			Conn: conn,
		}

		if err := server.Hub.Register(roomID, client, server); err != nil {
			log.Printf("hub.Register error: %v", err)
			conn.Close()
			return
		}

		// Block until the client disconnects, then clean up.
		// ReadMessages is already running in its own goroutine inside Register;
		// we wait for the connection to close by watching CloseMessage.
		conn.SetCloseHandler(func(code int, text string) error {
			server.Hub.Unregister(client)
			return nil
		})
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Listen for OS signals to trigger graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server listening on %s", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down...")

	cancel() // stop hub background goroutines

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped!")
}
