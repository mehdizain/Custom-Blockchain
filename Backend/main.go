package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
}

type Block struct {
	Index      int
	Timestamp  string
	Data       []string
	MerkleRoot string
	PrevHash   string
	Hash       string
	Nonce      int
}

type Blockchain struct {
	Blocks []Block
}

func calculateHash(block Block) string {
	record := fmt.Sprintf("%d%s%s%s%d",
		block.Index,
		block.Timestamp,
		block.MerkleRoot,
		block.PrevHash,
		block.Nonce,
	)

	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}
func calculateMerkleRoot(transactions []string) string {

	if len(transactions) == 0 {
		return ""
	}

	var hashes []string

	// Step 1: Hash each transaction
	for _, tx := range transactions {
		hash := sha256.Sum256([]byte(tx))
		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}

	// Step 2: Build tree until 1 hash remains
	for len(hashes) > 1 {

		// If odd number of hashes → duplicate last one
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}

		var newLevel []string

		for i := 0; i < len(hashes); i += 2 {
			combined := hashes[i] + hashes[i+1]
			hash := sha256.Sum256([]byte(combined))
			newLevel = append(newLevel, hex.EncodeToString(hash[:]))
		}

		hashes = newLevel
	}

	return hashes[0]
}
func createGenesisBlock() Block {

	data := []string{"l22-6870"} // your roll number

	block := Block{
		Index:     0,
		Timestamp: time.Now().String(),
		Data:      data,
		PrevHash:  "0",
		Nonce:     0,
	}

	block.MerkleRoot = calculateMerkleRoot(data)
	block.Hash = calculateHash(block)

	return block
}

func createBlock(data []string, prevBlock Block) Block {

	newBlock := Block{
		Index:     prevBlock.Index + 1,
		Timestamp: time.Now().String(),
		Data:      data,
		PrevHash:  prevBlock.Hash,
		Nonce:     0,
	}

	newBlock.MerkleRoot = calculateMerkleRoot(data)

	return newBlock
}
func mineBlock(block *Block, difficulty int) {
	prefix := ""
	for i := 0; i < difficulty; i++ {
		prefix += "0"
	}

	for {
		block.Hash = calculateHash(*block)
		if block.Hash[:difficulty] == prefix {
			break
		}
		block.Nonce++
	}
	fmt.Println("Block mined:", block.Hash)
}

func (bc *Blockchain) addBlock(data []string) {
	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	newBlock := createBlock(data, prevBlock)
	mineBlock(&newBlock, 2)
	bc.Blocks = append(bc.Blocks, newBlock)
}

func (bc *Blockchain) printBlockchain() {
	for _, block := range bc.Blocks {
		fmt.Printf("\nIndex: %d\n", block.Index)
		fmt.Printf("Timestamp: %s\n", block.Timestamp)
		fmt.Printf("Data: %v\n", block.Data)
		fmt.Printf("PrevHash: %s\n", block.PrevHash)
		fmt.Printf("Hash: %s\n", block.Hash)
		fmt.Printf("Nonce: %d\n", block.Nonce)
		fmt.Printf("MerkleRoot: %s\n", block.MerkleRoot)
	}
}

func (bc *Blockchain) searchData(query string) {
	for _, block := range bc.Blocks {
		for _, tx := range block.Data {
			if tx == query {
				fmt.Println("Data found in Block Index:", block.Index)
				return
			}
		}
	}
	fmt.Println("Data not found")
}

var blockchain Blockchain
var pendingTransactions []string

func getBlocks(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blockchain.Blocks)
}

type TransactionRequest struct {
	Data string `json:"data"`
}

func addTransaction(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		return
	}
	var tx TransactionRequest
	json.NewDecoder(r.Body).Decode(&tx)

	pendingTransactions = append(pendingTransactions, tx.Data)

	w.Write([]byte("Transaction Added"))
}
func mineHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		return
	}
	if len(pendingTransactions) == 0 {
		w.Write([]byte("No transactions to mine"))
		return
	}

	prevBlock := blockchain.Blocks[len(blockchain.Blocks)-1]
	newBlock := createBlock(pendingTransactions, prevBlock)

	mineBlock(&newBlock, 2)

	blockchain.Blocks = append(blockchain.Blocks, newBlock)

	pendingTransactions = []string{}

	w.Write([]byte("Block Mined Successfully"))
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		return
	}
	query := r.URL.Query().Get("data")

	for _, block := range blockchain.Blocks {
		for _, tx := range block.Data {
			if tx == query {
				json.NewEncoder(w).Encode(block)
				return
			}
		}
	}

	w.Write([]byte("Data Not Found"))
}
func main() {

	// Initialize Blockchain
	genesis := createGenesisBlock()
	blockchain.Blocks = append(blockchain.Blocks, genesis)

	// Routes
	http.HandleFunc("/blocks", getBlocks)
	http.HandleFunc("/add", addTransaction)
	http.HandleFunc("/mine", mineHandler)
	http.HandleFunc("/search", searchHandler)

	fmt.Println("Server running on port 8080...")
	http.ListenAndServe(":8080", nil)
}
