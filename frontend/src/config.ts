// Base URL for the prepaid-billing backend (Gin server).
// Example: http://localhost:8080
const BACKEND_URL =
    import.meta.env.VITE_PREPAID_BILLING_URL ||
    import.meta.env.VITE_BACKEND_URL ||
    "http://localhost:8080";

export default BACKEND_URL;