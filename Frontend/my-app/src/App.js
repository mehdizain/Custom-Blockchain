import React, { useState, useEffect } from "react";

function App() {

  const [blocks, setBlocks] = useState([]);
  const [transaction, setTransaction] = useState("");
  const [search, setSearch] = useState("");
  const [searchResult, setSearchResult] = useState(null);

  const API = "http://localhost:8080";

  // Fetch blockchain
  const fetchBlocks = async () => {
    const res = await fetch(`${API}/blocks`);
    const data = await res.json();
    setBlocks(data);
  };

  useEffect(() => {
    fetchBlocks();
  }, []);

  // Add transaction
  const addTransaction = async () => {
    await fetch(`${API}/add`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ data: transaction }),
    });
    alert("Transaction Added");
    setTransaction("");
  };

  // Mine block
  const mineBlock = async () => {
    await fetch(`${API}/mine`, { method: "POST" });
    alert("Block Mined");
    fetchBlocks();
  };

  // Search
  const searchData = async () => {
    const res = await fetch(`${API}/search?data=${search}`);
    const data = await res.json();
    setSearchResult(data);
  };

  return (
    <div style={{ padding: "20px" }}>
      <h1>Zain Blockchain</h1>

      <h3>Add Transaction</h3>
      <input
        value={transaction}
        onChange={(e) => setTransaction(e.target.value)}
        placeholder="Enter transaction"
      />
      <button onClick={addTransaction}>Add</button>

      <h3>Mine Block</h3>
      <button onClick={mineBlock}>Mine</button>

      <h3>Search</h3>
      <input
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        placeholder="Search transaction"
      />
      <button onClick={searchData}>Search</button>

      {searchResult && (
        <div>
          <h4>Search Result:</h4>
          <pre>{JSON.stringify(searchResult, null, 2)}</pre>
        </div>
      )}

      <h3>Blockchain</h3>
      {blocks.map((block) => (
        <div key={block.Index} style={{ border: "1px solid black", margin: "10px", padding: "10px" }}>
          <p><b>Index:</b> {block.Index}</p>
          <p><b>Timestamp:</b> {block.Timestamp}</p>
          <p><b>Data:</b> {block.Data.join(", ")}</p>
          <p><b>MerkleRoot:</b> {block.MerkleRoot}</p>
          <p><b>PrevHash:</b> {block.PrevHash}</p>
          <p><b>Hash:</b> {block.Hash}</p>
          <p><b>Nonce:</b> {block.Nonce}</p>
        </div>
      ))}
    </div>
  );
}

export default App;