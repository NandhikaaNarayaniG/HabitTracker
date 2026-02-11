
const http = require('http');

function post(path, data) {
    const options = {
        hostname: 'localhost',
        port: 3000,
        path: path,
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Content-Length': data.length
        }
    };

    const req = http.request(options, (res) => {
        let body = '';
        res.on('data', (chunk) => body += chunk);
        res.on('end', () => console.log(`POST ${path}: ${res.statusCode} ${body}`));
    });

    req.on('error', (e) => console.error(`POST ${path} Error: ${e.message}`));
    req.write(data);
    req.end();
}

function get(path) {
    http.get(`http://localhost:3000${path}`, (res) => {
        let body = '';
        res.on('data', (chunk) => body += chunk);
        res.on('end', () => console.log(`GET ${path}: ${res.statusCode} ${body}`));
    }).on('error', (e) => console.error(`GET ${path} Error: ${e.message}`));
}

// Run tests
console.log("Starting tests...");
get('/health');
setTimeout(() => post('/api/chat/message', JSON.stringify({ message: "I feel lazy" })), 500);
setTimeout(() => post('/api/chat/event', JSON.stringify({ event: "streak_broken" })), 1000);
