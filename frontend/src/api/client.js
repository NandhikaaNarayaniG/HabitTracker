
import axios from 'axios';

// Client for Go Backend (Port 8080 via Proxy)
const api = axios.create({
    baseURL: '/api/v1',
    headers: {
        'Content-Type': 'application/json',
    },
});

// Client for Node Chatbot (Port 3000 via Proxy)
const chatApi = axios.create({
    baseURL: '/api/chat',
    headers: {
        'Content-Type': 'application/json',
    },
});

// Add JWT to requests
api.interceptors.request.use((config) => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
});

export { api, chatApi };
