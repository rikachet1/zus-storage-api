package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/0chain/gosdk/core/client"
)

// Config struct matches the fields in your config.json file
type Config struct {
	WalletJSON              string `json:"wallet_json"`
	BlockWorker             string `json:"block_worker"`
	ChainID                 string `json:"chain_id"`
	SignatureScheme         string `json:"signature_scheme"`
	MinSubmit               int    `json:"min_submit"`
	MinConfirmation         int    `json:"min_confirmation"`
	ConfirmationChainLength int    `json:"confirmation_chain_length"`
	SharderConsensous       int    `json:"sharder_consensous"`
}

func InitSDKHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	configPath := "./config.json" // Adjust this if necessary

	// Read and parse the config file
	file, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("Failed to read config.json: %v\n", err)
		http.Error(w, "Failed to read config.json: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var config Config
	err = json.Unmarshal(file, &config)
	if err != nil {
		log.Printf("Invalid config.json: %v\n", err)
		http.Error(w, "Invalid config.json: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Validate wallet JSON path
	if config.WalletJSON == "" {
		log.Println("Wallet JSON path is missing in config.json")
		http.Error(w, "Missing wallet JSON path", http.StatusBadRequest)
		return
	}

	// Check if the wallet file exists
	if _, err := os.Stat(config.WalletJSON); os.IsNotExist(err) {
		log.Printf("Wallet JSON file does not exist: %v\n", config.WalletJSON)
		http.Error(w, "Wallet JSON file not found: "+config.WalletJSON, http.StatusBadRequest)
		return
	}

	// Read wallet JSON content
	walletContent, err := os.ReadFile(config.WalletJSON)
	if err != nil {
		log.Printf("Failed to read wallet JSON file: %v\n", err)
		http.Error(w, "Failed to read wallet JSON: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Initialize SDK with the wallet content
	err = client.InitSDK(
		string(walletContent),  // Pass the wallet JSON as a string
		config.BlockWorker,     // https://mainnet.zus.network/dns
		config.ChainID,         // main chain the network is on
		config.SignatureScheme, // suggested by Zus - bls0chain
		0,                      // Nonce
		true,                   // Add wallet
		0,                      // Txn Fee
		config.MinSubmit,
		config.MinConfirmation,
		config.ConfirmationChainLength,
		config.SharderConsensous,
	)
	if err != nil {
		log.Printf("SDK initialization failed: %v\n", err)
		http.Error(w, "SDK initialization failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Züs SDK initialized successfully")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "SDK initialized successfully"}`))
}
