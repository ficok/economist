import axios from "axios";

export const client = axios.create({
    baseURL: "/api",
    timeout: 10_000,
    headers: { "Content-Type": "application/json"},
    //withCredentials: true,
})