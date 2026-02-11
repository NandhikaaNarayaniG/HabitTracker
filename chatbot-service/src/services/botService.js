
const rules = require('../config/rules');

class BotService {
    /**
     * propertly handle user input to return a motivational response
     * @param {string} userMessage 
     * @returns {string} response
     */
    getResponse(userMessage) {
        if (!userMessage) return rules.default;

        const lowerCaseMessage = userMessage.toLowerCase();

        for (const [keyword, response] of Object.entries(rules.keywords)) {
            if (lowerCaseMessage.includes(keyword)) {
                return response;
            }
        }

        return rules.default;
    }

    /**
     * handle system events to return an accountability response
     * @param {string} eventType 
     * @returns {string} response
     */
    handleEvent(eventType) {
        if (!eventType) return null;

        return rules.events[eventType] || null;
    }
}

module.exports = new BotService();
