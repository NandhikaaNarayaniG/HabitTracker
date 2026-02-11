
require('dotenv').config();
const express = require('express');
const bodyParser = require('body-parser');
const cors = require('cors');
const morgan = require('morgan');

const chatRoutes = require('./routes/chatRequest');
const eventRoutes = require('./routes/eventRequest');

const app = express();
const PORT = process.env.PORT || 3000;

// Middleware
app.use(cors());
app.use(bodyParser.json());
app.use(morgan('dev'));

// Routes
app.use('/api/chat/message', chatRoutes);
app.use('/api/chat/event', eventRoutes);

// Health Check
app.get('/health', (req, res) => {
    res.status(200).json({ status: 'OK', service: 'Focus Tracker Chatbot' });
});

// Start Server
app.listen(PORT, () => {
    console.log(`Chatbot Service running on port ${PORT}`);
});
