
const express = require('express');
const router = express.Router();
const botService = require('../services/botService');

router.post('/', (req, res) => {
    const { message } = req.body;

    if (!message) {
        return res.status(400).json({ error: "Message is required" });
    }

    const response = botService.getResponse(message);

    res.json({
        response: response,
        timestamp: new Date().toISOString()
    });
});

module.exports = router;
