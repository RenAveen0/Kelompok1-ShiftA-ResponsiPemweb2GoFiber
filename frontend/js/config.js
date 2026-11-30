// Lokal: backend di localhost:3000. Produksi: API satu origin dengan frontend (Reverse Proxy /api).
window.API_URL = (location.hostname === "localhost" || location.hostname === "127.0.0.1")
  ? "http://localhost:3000/api"
  : "/api";
