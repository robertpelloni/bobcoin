package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func newTestSuperTorrentService(t *testing.T) *SuperTorrentService {
	t.Helper()
	tmp := t.TempDir()
	// Hermetic by default: mock the lattice and game-server endpoints the
	// service dials so no test depends on live :4001/:3001 (which flaked on
	// whatever was listening, especially when the E2E harness spawned extra
	// service instances). Tests needing specific responses override cfg.LatticeURL
	// (and friends) with their own httptest mock afterwards.
	mockLattice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/frontier/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"frontier": "hermetic-frontier", "balance": 1000000.0, "height": 10.0})
		case strings.HasPrefix(r.URL.Path, "/pending/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"pending": []interface{}{}})
		case r.URL.Path == "/process":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "hermetic-hash"})
		case r.URL.Path == "/market/bids":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"bids": []interface{}{}})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "trustScores": map[string]float64{}})
		}
	}))
	mockGameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "hermetic-mint-hash"})
	}))
	cfg := Config{
		Port:          "0",
		LatticeURL:    mockLattice.URL,
		GameServerURL: mockGameServer.URL,
		UploadsDir:    tmp + "/uploads",
		DownloadsDir:  tmp + "/downloads",
		ShardsDir:     tmp + "/shards",
		ManifestsDir:  tmp + "/manifests",
		WalletFile:    tmp + "/wallet.json",
		TorrentsFile:  tmp + "/torrents.json",
	}
	service, err := NewSuperTorrentService(cfg)
	if err != nil {
		mockLattice.Close()
		mockGameServer.Close()
		t.Fatalf("failed to create test supertorrent service: %v", err)
	}
	t.Cleanup(func() {
		mockLattice.Close()
		mockGameServer.Close()
	})
	return service
}

func TestNewSuperTorrentServiceLoadsRegistryAndCoreAnchors(t *testing.T) {
	tmp := t.TempDir()
	torrentsPath := tmp + "/torrents.json"
	preloaded := []map[string]interface{}{{
		"magnet":   "magnet:?xt=urn:btih:feedfeedfeedfeedfeedfeedfeedfeedfeedfeed",
		"infoHash": "feedfeedfeedfeedfeedfeedfeedfeedfeedfeed",
		"name":     "preloaded.bin",
		"addedAt":  float64(1),
		"accepted": true,
	}}
	encoded, _ := json.Marshal(preloaded)
	if err := os.WriteFile(torrentsPath, encoded, 0o644); err != nil {
		t.Fatalf("failed to seed torrent registry: %v", err)
	}

	cfg := Config{
		Port:          "0",
		LatticeURL:    "http://localhost:4001",
		GameServerURL: "http://localhost:3001",
		UploadsDir:    tmp + "/uploads",
		DownloadsDir:  tmp + "/downloads",
		WalletFile:    tmp + "/wallet.json",
		TorrentsFile:  torrentsPath,
	}
	service, err := NewSuperTorrentService(cfg)
	if err != nil {
		t.Fatalf("failed to create supertorrent service: %v", err)
	}

	service.mu.RLock()
	defer service.mu.RUnlock()
	if _, ok := service.torrents["feedfeedfeedfeedfeedfeedfeedfeedfeedfeed"]; !ok {
		t.Fatalf("expected preloaded torrent registry entry to be loaded")
	}
	for _, anchor := range coreArcadeAnchors {
		infoHash := magnetInfoHash(anchor.Magnet)
		if _, ok := service.torrents[infoHash]; !ok {
			t.Fatalf("expected core anchor %s to be tracked", infoHash)
		}
	}
}

func TestStatsEndpointReportsTrackedTorrents(t *testing.T) {
	service := newTestSuperTorrentService(t)
	service.trackTorrent(TorrentRecord{Magnet: "magnet:?xt=urn:btih:abcdefabcdefabcdefabcdefabcdefabcdefabcd", InfoHash: "abcdefabcdefabcdefabcdefabcdefabcdefabcd", Name: "demo.bin", Size: 321, AddedAt: 1, Source: "test", Accepted: true})

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()
	service.handleStats(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected stats success, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode stats response: %v", err)
	}
	storage, ok := body["storage"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected storage stats object, got %v", body["storage"])
	}
	if storage["totalSize"] != float64(321) {
		t.Fatalf("expected totalSize 321, got %v", storage["totalSize"])
	}
	torrents, ok := storage["torrents"].([]interface{})
	if !ok || len(torrents) == 0 {
		t.Fatalf("expected tracked torrents in stats response, got %v", storage["torrents"])
	}
	found := false
	for _, item := range torrents {
		entry := item.(map[string]interface{})
		if entry["infoHash"] == "abcdefabcdefabcdefabcdefabcdefabcdefabcd" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected tracked torrent infoHash to appear in stats response, got %v", torrents)
	}
}

func TestManifestAndShardEndpoints(t *testing.T) {
	service := newTestSuperTorrentService(t)
	shardData := []byte("hello shard")
	encodedShard := base64.StdEncoding.EncodeToString(shardData)

	uploadReq := httptest.NewRequest(http.MethodPost, "/upload-shard", strings.NewReader(`{"hash":"shard-hash-1","data":"`+encodedShard+`"}`))
	uploadReq.Host = "example.com"
	uploadRec := httptest.NewRecorder()
	service.handleUploadShard(uploadRec, uploadReq)
	if uploadRec.Code != http.StatusOK {
		t.Fatalf("expected upload shard success, got %d with %s", uploadRec.Code, uploadRec.Body.String())
	}
	var uploadBody map[string]interface{}
	if err := json.Unmarshal(uploadRec.Body.Bytes(), &uploadBody); err != nil {
		t.Fatalf("failed to decode upload shard response: %v", err)
	}
	if uploadBody["url"] != "http://example.com/shards/shard-hash-1" {
		t.Fatalf("expected absolute shard URL, got %v", uploadBody["url"])
	}
	storedShard, err := os.ReadFile(service.cfg.ShardsDir + "/shard-hash-1")
	if err != nil {
		t.Fatalf("expected shard file to be written, got %v", err)
	}
	if string(storedShard) != string(shardData) {
		t.Fatalf("expected stored shard data to round-trip")
	}

	manifestPayload := `{"manifest":{"manifestId":"manifest-1","locator":"bobtorrent://manifest/manifest-1","manifestUrl":"/manifests/manifest-1","name":"manifest.json","erasure":{"shards":[{"index":0,"hash":"shard-hash-1","url":"/shards/shard-hash-1"}]}}}`
	publishReq := httptest.NewRequest(http.MethodPost, "/publish-manifest", strings.NewReader(manifestPayload))
	publishReq.Host = "example.com"
	publishRec := httptest.NewRecorder()
	service.handlePublishManifest(publishRec, publishReq)
	if publishRec.Code != http.StatusOK {
		t.Fatalf("expected publish manifest success, got %d with %s", publishRec.Code, publishRec.Body.String())
	}
	var publishBody map[string]interface{}
	if err := json.Unmarshal(publishRec.Body.Bytes(), &publishBody); err != nil {
		t.Fatalf("failed to decode publish manifest response: %v", err)
	}
	if publishBody["manifestUrl"] != "http://example.com/manifests/manifest-1" {
		t.Fatalf("expected absolute manifest URL, got %v", publishBody["manifestUrl"])
	}

	listRec := httptest.NewRecorder()
	service.handleListManifests(listRec, httptest.NewRequest(http.MethodGet, "/manifests", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected manifest list success, got %d", listRec.Code)
	}
	var listBody map[string]interface{}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("failed to decode manifest list: %v", err)
	}
	listedManifests, ok := listBody["manifests"].([]interface{})
	if !ok || len(listedManifests) != 1 {
		t.Fatalf("expected one listed manifest, got %v", listBody["manifests"])
	}

	manifestRec := httptest.NewRecorder()
	service.handleGetManifest(manifestRec, httptest.NewRequest(http.MethodGet, "/manifests/manifest-1", nil))
	if manifestRec.Code != http.StatusOK {
		t.Fatalf("expected manifest fetch success, got %d", manifestRec.Code)
	}
	var manifest map[string]interface{}
	if err := json.Unmarshal(manifestRec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("failed to decode fetched manifest: %v", err)
	}
	if manifest["manifestId"] != "manifest-1" {
		t.Fatalf("expected fetched manifestId manifest-1, got %v", manifest["manifestId"])
	}

	shardRec := httptest.NewRecorder()
	service.handleGetShard(shardRec, httptest.NewRequest(http.MethodGet, "/shards/shard-hash-1", nil))
	if shardRec.Code != http.StatusOK {
		t.Fatalf("expected shard fetch success, got %d", shardRec.Code)
	}
	if shardRec.Body.String() != string(shardData) {
		t.Fatalf("expected shard bytes to round-trip, got %q", shardRec.Body.String())
	}
}

func TestMultiRoomMatchmaking(t *testing.T) {
	service := newTestSuperTorrentService(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/", service.handleRoot)
	server := httptest.NewServer(withCORS(mux))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/"

	conn1, _, _ := websocket.DefaultDialer.Dial(wsURL, nil)
	defer conn1.Close()
	_ = conn1.WriteJSON(SignalMessage{Type: "FIND_MATCH", RoomID: "private-room"})

	conn2, _, _ := websocket.DefaultDialer.Dial(wsURL, nil)
	defer conn2.Close()
	_ = conn2.WriteJSON(SignalMessage{Type: "FIND_MATCH", RoomID: "different-room"})

	conn3, _, _ := websocket.DefaultDialer.Dial(wsURL, nil)
	defer conn3.Close()
	_ = conn3.WriteJSON(SignalMessage{Type: "FIND_MATCH", RoomID: "private-room"})

	var msg1, msg3 SignalMessage
	_ = conn1.ReadJSON(&msg1)
	_ = conn3.ReadJSON(&msg3)

	if msg1.Type != "MATCH_FOUND" || msg1.RoomID != "private-room" {
		t.Fatalf("expected match in private-room, got %+v", msg1)
	}
}

func TestMatchmakingSignalingFlow(t *testing.T) {
	service := newTestSuperTorrentService(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/", service.handleRoot)
	server := httptest.NewServer(withCORS(mux))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/"
	connOne, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to connect first websocket client: %v", err)
	}
	defer connOne.Close()
	connTwo, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to connect second websocket client: %v", err)
	}
	defer connTwo.Close()

	if err := connOne.WriteJSON(SignalMessage{Type: "FIND_MATCH"}); err != nil {
		t.Fatalf("failed to queue first player: %v", err)
	}
	if err := connTwo.WriteJSON(SignalMessage{Type: "FIND_MATCH"}); err != nil {
		t.Fatalf("failed to queue second player: %v", err)
	}

	_ = connOne.SetReadDeadline(time.Now().Add(2 * time.Second))
	_ = connTwo.SetReadDeadline(time.Now().Add(2 * time.Second))
	var msgOne, msgTwo SignalMessage
	if err := connOne.ReadJSON(&msgOne); err != nil {
		t.Fatalf("failed to read first matchmaking response: %v", err)
	}
	if err := connTwo.ReadJSON(&msgTwo); err != nil {
		t.Fatalf("failed to read second matchmaking response: %v", err)
	}
	if msgOne.Type != "MATCH_FOUND" || msgTwo.Type != "MATCH_FOUND" {
		t.Fatalf("expected both players to receive match notifications, got %+v and %+v", msgOne, msgTwo)
	}
	if msgOne.Initiator == msgTwo.Initiator {
		t.Fatalf("expected exactly one initiator, got %+v and %+v", msgOne, msgTwo)
	}

	signalPayload := map[string]interface{}{"offer": "demo-offer"}
	if err := connOne.WriteJSON(SignalMessage{Type: "SIGNAL", Signal: signalPayload}); err != nil {
		t.Fatalf("failed to send signal through matchmaking channel: %v", err)
	}
	_ = connTwo.SetReadDeadline(time.Now().Add(2 * time.Second))
	var relayed SignalMessage
	if err := connTwo.ReadJSON(&relayed); err != nil {
		t.Fatalf("failed to read relayed signal: %v", err)
	}
	if relayed.Type != "SIGNAL" {
		t.Fatalf("expected SIGNAL relay, got %+v", relayed)
	}

	if err := connOne.Close(); err != nil {
		t.Fatalf("failed to close initiator connection: %v", err)
	}
	_ = connTwo.SetReadDeadline(time.Now().Add(2 * time.Second))
	var disconnect SignalMessage
	if err := connTwo.ReadJSON(&disconnect); err != nil {
		t.Fatalf("failed to read disconnect notice: %v", err)
	}
	if disconnect.Type != "OPPONENT_DISCONNECTED" {
		t.Fatalf("expected opponent disconnect notice, got %+v", disconnect)
	}
}

func TestCompatibilityProxyForMint(t *testing.T) {
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mint" {
			t.Fatalf("expected proxied /mint path, got %s", r.URL.Path)
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode proxied mint payload: %v", err)
		}
		if payload["amount"] != float64(5) {
			t.Fatalf("expected forwarded mint amount, got %v", payload["amount"])
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "tx": "minted"})
	}))
	defer gameServer.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL
	req := httptest.NewRequest(http.MethodPost, "/mint", strings.NewReader(`{"amount":5,"reason":"proxy-test"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	service.handleProxyMint(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected proxied mint success, got %d with %s", rec.Code, rec.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode proxied mint response: %v", err)
	}
	if body["tx"] != "minted" {
		t.Fatalf("expected proxied mint response, got %v", body)
	}
}

func TestCompatibilityProxyForSubmitProofAndFHE(t *testing.T) {
	var sawSubmitProof bool
	var sawFHE bool
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/submit-proof":
			sawSubmitProof = true
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("failed to decode proxied submit-proof payload: %v", err)
			}
			proof := payload["proof"].(map[string]interface{})
			publicValues := proof["publicValues"].(map[string]interface{})
			if publicValues["score"] != float64(1234) {
				t.Fatalf("expected forwarded proof score, got %v", publicValues["score"])
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "zkVerified": true})
		case "/fhe-oracle":
			sawFHE = true
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("failed to decode proxied fhe payload: %v", err)
			}
			if payload["cipherText"] != "cipher-demo" {
				t.Fatalf("expected forwarded cipherText, got %v", payload["cipherText"])
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "resultCipher": "cipher-result"})
		default:
			t.Fatalf("unexpected proxied path: %s", r.URL.Path)
		}
	}))
	defer gameServer.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL

	submitReq := httptest.NewRequest(http.MethodPost, "/submit-proof", strings.NewReader(`{"proof":{"publicValues":{"score":1234}}}`))
	submitReq.Header.Set("Content-Type", "application/json")
	submitRec := httptest.NewRecorder()
	service.handleProxySubmitProof(submitRec, submitReq)
	if submitRec.Code != http.StatusOK {
		t.Fatalf("expected proxied submit-proof success, got %d with %s", submitRec.Code, submitRec.Body.String())
	}

	fheReq := httptest.NewRequest(http.MethodPost, "/fhe-oracle", strings.NewReader(`{"cipherText":"cipher-demo"}`))
	fheReq.Header.Set("Content-Type", "application/json")
	fheRec := httptest.NewRecorder()
	service.handleProxyFHEOracle(fheRec, fheReq)
	if fheRec.Code != http.StatusOK {
		t.Fatalf("expected proxied fhe-oracle success, got %d with %s", fheRec.Code, fheRec.Body.String())
	}

	if !sawSubmitProof || !sawFHE {
		t.Fatalf("expected both submit-proof and fhe-oracle proxy paths to be exercised")
	}
}

func TestCompatibilityProxyForTransactions(t *testing.T) {
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions" {
			t.Fatalf("expected proxied /transactions path, got %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{{"id": "tx-1", "type": "MINT"}})
	}))
	defer gameServer.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL
	rec := httptest.NewRecorder()
	service.handleProxyTransactions(rec, httptest.NewRequest(http.MethodGet, "/transactions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected proxied transactions success, got %d", rec.Code)
	}
	var body []map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode proxied transactions response: %v", err)
	}
	if len(body) != 1 || body[0]["id"] != "tx-1" {
		t.Fatalf("expected proxied transactions payload, got %v", body)
	}
}

func TestCompatibilityProxyForMarketEndpoints(t *testing.T) {
	var sawBid, sawBids, sawAccept bool
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/market/bid":
			sawBid = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "id": 7})
		case "/market/bids":
			sawBids = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"bids": []map[string]interface{}{{"id": 7, "status": "OPEN"}}})
		case "/market/accept":
			sawAccept = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
		default:
			t.Fatalf("unexpected market proxy path: %s", r.URL.Path)
		}
	}))
	defer gameServer.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL

	bidReq := httptest.NewRequest(http.MethodPost, "/market/bid", strings.NewReader(`{"magnet":"m","amount":1}`))
	bidReq.Header.Set("Content-Type", "application/json")
	bidRec := httptest.NewRecorder()
	service.handleProxyMarketBid(bidRec, bidReq)
	if bidRec.Code != http.StatusOK {
		t.Fatalf("expected proxied market bid success, got %d", bidRec.Code)
	}

	bidsRec := httptest.NewRecorder()
	service.handleProxyMarketBids(bidsRec, httptest.NewRequest(http.MethodGet, "/market/bids", nil))
	if bidsRec.Code != http.StatusOK {
		t.Fatalf("expected proxied market bids success, got %d", bidsRec.Code)
	}

	acceptReq := httptest.NewRequest(http.MethodPost, "/market/accept", strings.NewReader(`{"bidId":7,"nodeId":"n"}`))
	acceptReq.Header.Set("Content-Type", "application/json")
	acceptRec := httptest.NewRecorder()
	service.handleProxyMarketAccept(acceptRec, acceptReq)
	if acceptRec.Code != http.StatusOK {
		t.Fatalf("expected proxied market accept success, got %d", acceptRec.Code)
	}

	if !sawBid || !sawBids || !sawAccept {
		t.Fatalf("expected all market proxy paths to be exercised")
	}
}

func TestRootStatusEndpoint(t *testing.T) {
	service := newTestSuperTorrentService(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	service.handleRoot(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected root status success, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode root status response: %v", err)
	}
	if body["status"] != "online" {
		t.Fatalf("expected online root status, got %v", body["status"])
	}
}

func TestStatusEndpoint(t *testing.T) {
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status" {
			t.Fatalf("expected proxied /status path, got %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "online", "service": "Go Game Server orchestrator", "version": "0.2.0-go"})
	}))
	defer gameServer.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()
	service.handleStatus(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected /status success, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode status response: %v", err)
	}
	if body["status"] != "online" || body["service"] != "Go Game Server orchestrator" {
		t.Fatalf("expected proxied game-server status payload, got %v", body)
	}
}

func TestUploadShardRejectsInvalidBase64(t *testing.T) {
	service := newTestSuperTorrentService(t)
	req := httptest.NewRequest(http.MethodPost, "/upload-shard", strings.NewReader(`{"hash":"bad-shard","data":"%%%not-base64%%%"}`))
	rec := httptest.NewRecorder()
	service.handleUploadShard(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid base64 shard rejection, got %d with %s", rec.Code, rec.Body.String())
	}
}

func TestManifestAndShardMissingPaths(t *testing.T) {
	service := newTestSuperTorrentService(t)
	manifestRec := httptest.NewRecorder()
	service.handleGetManifest(manifestRec, httptest.NewRequest(http.MethodGet, "/manifests/missing", nil))
	if manifestRec.Code != http.StatusNotFound {
		t.Fatalf("expected missing manifest 404, got %d", manifestRec.Code)
	}
	shardRec := httptest.NewRecorder()
	service.handleGetShard(shardRec, httptest.NewRequest(http.MethodGet, "/shards/missing", nil))
	if shardRec.Code != http.StatusNotFound {
		t.Fatalf("expected missing shard 404, got %d", shardRec.Code)
	}
}

func TestHandleAddAndRemoveTorrent(t *testing.T) {
	service := newTestSuperTorrentService(t)

	addReq := httptest.NewRequest(http.MethodPost, "/add-torrent", strings.NewReader(`{"magnet":"magnet:?xt=urn:btih:abcdefabcdefabcdefabcdefabcdefabcdefabcd","name":"demo"}`))
	addRec := httptest.NewRecorder()
	service.handleAddTorrent(addRec, addReq)
	if addRec.Code != http.StatusOK {
		t.Fatalf("expected add torrent success, got %d", addRec.Code)
	}

	infoHash := magnetInfoHash("magnet:?xt=urn:btih:abcdefabcdefabcdefabcdefabcdefabcdefabcd")
	service.mu.RLock()
	_, ok := service.torrents[infoHash]
	service.mu.RUnlock()
	if !ok {
		t.Fatalf("expected tracked torrent to be added")
	}

	removeReq := httptest.NewRequest(http.MethodPost, "/remove-torrent", strings.NewReader(`{"infoHash":"`+infoHash+`"}`))
	removeRec := httptest.NewRecorder()
	service.handleRemoveTorrent(removeRec, removeReq)
	if removeRec.Code != http.StatusOK {
		t.Fatalf("expected remove torrent success, got %d", removeRec.Code)
	}

	service.mu.RLock()
	_, ok = service.torrents[infoHash]
	service.mu.RUnlock()
	if ok {
		t.Fatalf("expected tracked torrent to be removed")
	}
}

func TestSporaEndpoint(t *testing.T) {
	service := newTestSuperTorrentService(t)
	req := httptest.NewRequest(http.MethodGet, "/spora/12345", nil)
	rec := httptest.NewRecorder()
	service.handleSpora(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected spora success, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode spora response: %v", err)
	}
	if body["success"] != true {
		t.Fatalf("expected spora success payload, got %v", body)
	}
	// Regression (v8.117.1): callers send the challenge as a DECIMAL string
	// (parseInt(prevHash[:8], 16) in the frontend). The endpoint must echo it
	// back as the same decimal value, not re-parse the digits as hex
	// (which turned 4102374674 into 279210051188 and failed lattice checks).
	spora, ok := body["spora"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected spora object, got %v", body)
	}
	if got := spora["challenge"]; got != float64(12345) {
		t.Fatalf("expected decimal challenge 12345 echoed back, got %v", got)
	}
}

func TestAcceptBidOnLattice(t *testing.T) {
	var processedBlock map[string]interface{}
	lattice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/frontier/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"frontier": "abcdef1234567890abcdef1234567890abcdef12", "balance": 10.0, "height": 2})
		case r.URL.Path == "/process":
			_ = json.NewDecoder(r.Body).Decode(&processedBlock)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "accepted-block-hash"})
		default:
			t.Fatalf("unexpected lattice path: %s", r.URL.Path)
		}
	}))
	defer lattice.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.LatticeURL = lattice.URL

	bid := Bid{ID: "bid-hash-123", Magnet: "magnet:?xt=urn:btih:feedfeedfeedfeedfeedfeedfeedfeedfeedfeed", Amount: 25, Status: "OPEN"}
	if err := service.acceptBidOnLattice(bid); err != nil {
		t.Fatalf("expected acceptBidOnLattice to succeed, got %v", err)
	}

	blockPayload, ok := processedBlock["block"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected process payload to include block")
	}
	if blockPayload["type"] != "accept_bid" {
		t.Fatalf("expected accept_bid block type, got %v", blockPayload["type"])
	}
	if blockPayload["link"] != bid.ID {
		t.Fatalf("expected block link %q, got %v", bid.ID, blockPayload["link"])
	}
}

func TestBootstrapWalletOnLattice(t *testing.T) {
	var openedBlock map[string]interface{}
	var mintRequested bool
	gameServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mint" {
			t.Fatalf("unexpected game server path: %s", r.URL.Path)
		}
		mintRequested = true
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "bootstrap-send-hash"})
	}))
	defer gameServer.Close()

	var frontierCalls int
	lattice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/frontier/"):
			frontierCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case strings.HasPrefix(r.URL.Path, "/pending/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"pending": []map[string]interface{}{{"hash": "bootstrap-send-hash", "amount": 1.0}}})
		case r.URL.Path == "/process":
			_ = json.NewDecoder(r.Body).Decode(&openedBlock)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "opened-hash"})
		default:
			t.Fatalf("unexpected lattice path: %s", r.URL.Path)
		}
	}))
	defer lattice.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.GameServerURL = gameServer.URL
	service.cfg.LatticeURL = lattice.URL
	if err := service.bootstrapWalletOnLatticeOnce(); err != nil {
		t.Fatalf("expected bootstrap flow to succeed, got %v", err)
	}

	if !mintRequested {
		t.Fatalf("expected bootstrap flow to request mint")
	}
	if frontierCalls == 0 {
		t.Fatalf("expected bootstrap flow to query frontier")
	}
	blockPayload, ok := openedBlock["block"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bootstrap process call to include block payload")
	}
	if blockPayload["type"] != "open" {
		t.Fatalf("expected bootstrap block type open, got %v", blockPayload["type"])
	}
	if blockPayload["link"] != "bootstrap-send-hash" {
		t.Fatalf("expected bootstrap link to target mint hash, got %v", blockPayload["link"])
	}
}

func TestProcessOpenBidsOnceSkipsTrackedMagnet(t *testing.T) {
	var processCalls int
	lattice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/market/bids":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"bids": []map[string]interface{}{{"id": "open-bid-1", "magnet": "magnet:?xt=urn:btih:1234512345123451234512345123451234512345", "amount": 7.5, "status": "OPEN"}}})
		case strings.HasPrefix(r.URL.Path, "/frontier/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"frontier": "abcdef1234567890abcdef1234567890abcdef12", "balance": 10.0, "height": 2})
		case r.URL.Path == "/process":
			processCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "accepted-block-hash"})
		default:
			t.Fatalf("unexpected lattice path during skip test: %s", r.URL.Path)
		}
	}))
	defer lattice.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.LatticeURL = lattice.URL
	service.trackTorrent(TorrentRecord{Magnet: "magnet:?xt=urn:btih:1234512345123451234512345123451234512345", InfoHash: magnetInfoHash("magnet:?xt=urn:btih:1234512345123451234512345123451234512345"), Name: "already-tracked.bin", AddedAt: 1, Accepted: true})
	if err := service.processOpenBidsOnce(); err != nil {
		t.Fatalf("expected processOpenBidsOnce skip path to succeed, got %v", err)
	}
	if processCalls != 0 {
		t.Fatalf("expected no process call for already tracked magnet, got %d", processCalls)
	}
}

func TestProcessOpenBidsOnce(t *testing.T) {
	var processedBlock map[string]interface{}
	lattice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/market/bids":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"bids": []map[string]interface{}{{"id": "open-bid-1", "magnet": "magnet:?xt=urn:btih:1234512345123451234512345123451234512345", "amount": 7.5, "status": "OPEN"}}})
		case strings.HasPrefix(r.URL.Path, "/frontier/"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"frontier": "abcdef1234567890abcdef1234567890abcdef12", "balance": 10.0, "height": 2})
		case r.URL.Path == "/process":
			_ = json.NewDecoder(r.Body).Decode(&processedBlock)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "hash": "accepted-block-hash"})
		default:
			t.Fatalf("unexpected lattice path during open-bid scan: %s", r.URL.Path)
		}
	}))
	defer lattice.Close()

	service := newTestSuperTorrentService(t)
	service.cfg.LatticeURL = lattice.URL
	if err := service.processOpenBidsOnce(); err != nil {
		t.Fatalf("expected processOpenBidsOnce to succeed, got %v", err)
	}

	infoHash := magnetInfoHash("magnet:?xt=urn:btih:1234512345123451234512345123451234512345")
	service.mu.RLock()
	_, ok := service.torrents[infoHash]
	service.mu.RUnlock()
	if !ok {
		t.Fatalf("expected open bid magnet to be tracked after processing")
	}
	blockPayload, ok := processedBlock["block"].(map[string]interface{})
	if !ok || blockPayload["type"] != "accept_bid" {
		t.Fatalf("expected accept_bid block submission after processing open bids, got %+v", processedBlock)
	}
}

func TestHandleUploadTracksTorrent(t *testing.T) {
	service := newTestSuperTorrentService(t)
	body := &strings.Builder{}
	writer := multipartNewWriter(body)
	writer.WriteField("noop", "1")
	if err := writer.WriteFile("file", "demo.bin", "hello world"); err != nil {
		t.Fatalf("failed to prepare multipart upload: %v", err)
	}
	contentType := writer.CloseAndGetContentType()

	req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(body.String()))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	service.handleUpload(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected upload success, got %d with %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode upload response: %v", err)
	}
	infoHash, _ := resp["infoHash"].(string)
	service.mu.RLock()
	_, ok := service.torrents[infoHash]
	service.mu.RUnlock()
	if !ok {
		t.Fatalf("expected uploaded file to be tracked as torrent")
	}
}

type multipartWriterHelper struct {
	builder     *strings.Builder
	boundary    string
	contentType string
}

func multipartNewWriter(builder *strings.Builder) *multipartWriterHelper {
	boundary := "go-supertorrent-test-boundary"
	return &multipartWriterHelper{builder: builder, boundary: boundary, contentType: "multipart/form-data; boundary=" + boundary}
}

func (w *multipartWriterHelper) WriteField(name, value string) {
	w.builder.WriteString("--" + w.boundary + "\r\n")
	w.builder.WriteString("Content-Disposition: form-data; name=\"" + name + "\"\r\n\r\n")
	w.builder.WriteString(value + "\r\n")
}

func (w *multipartWriterHelper) WriteFile(fieldName, fileName, content string) error {
	w.builder.WriteString("--" + w.boundary + "\r\n")
	w.builder.WriteString("Content-Disposition: form-data; name=\"" + fieldName + "\"; filename=\"" + fileName + "\"\r\n")
	w.builder.WriteString("Content-Type: application/octet-stream\r\n\r\n")
	w.builder.WriteString(content + "\r\n")
	return nil
}

func (w *multipartWriterHelper) CloseAndGetContentType() string {
	w.builder.WriteString("--" + w.boundary + "--\r\n")
	return w.contentType
}
