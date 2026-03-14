# Custom Blockchain

A simple blockchain implementation featuring a Go backend and a React frontend. The application features block mining, transaction handling, a Merkle tree implementation, and a mechanism to search for data across the blockchain.

## Features

- **Store Transactions:** Add transactions to a pool of pending transactions.
- **Block Mining:** Create new blocks by putting pending transactions together. Features Proof-of-Work (PoW) with adjustable difficulty.
- **Merkle Trees:** Automatically computes the Merkle root of all block transactions.
- **Search Data:** Easily look up specific transactions within the blockchain.
- **RESTful API:** Developed with an easy to use Go HTTP server.
- **React UI:** User interface built in React to view blockchain data seamlessly.

## Project Structure

- `Backend/`: The core blockchain logic implemented in Go.
  - Generates the Genesis Block.
  - Maintains the blockchain array in memory.
  - Computes standard SHA-256 hashes and handles Merkle Root functionality.
- `Frontend/my-app/`: The UI built in React application where you can interact with the endpoints.

## Getting Started

### Prerequisites

- Go (1.20+ recommended)
- Node.js & npm

### Backend Setup

Navigate to the backend directory and run the Go server:

```bash
cd Backend
go run main.go
```
The backend server should now be running on `http://localhost:8080`.

### Frontend Setup

Open a new terminal, navigate to the frontend directory, install dependencies, and start the app:

```bash
cd Frontend/my-app
npm install
npm start
```
The frontend should start on `http://localhost:3000`.

## API Endpoints

- `GET /blocks`: Returns the complete blockchain in JSON format.
- `POST /add`: Adds a new transaction. (Expects JSON body: `{"data": "transaction text"}`)
- `GET /mine`: Mines a new block using pending transactions.
- `GET /search?data=query`: Searches for a specific transaction by query string.
