
const express = require('express');
const router = express.Router();
const botService = require('../services/botService');

router.post('/', (req, res) => {
    const { event } = req.body;

    if (!event) {
        return res.status(400).json({ error: "Event type is required" });
    }

    const response = botService.handleEvent(event);

    if (!response) {
        return res.status(404).json({ error: "Unknown event type or no response configured" });
    }

    // In a real system, this might trigger a push notification or email.
    // For now, we return the message that *would* be sent.
    res.json({
        message: response,
        action: "notification_simulated",
        timestamp: new Date().toISOString()
    });
});

module.exports = router;
