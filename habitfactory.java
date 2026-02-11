class HabitFactory {
    public static HabitSystem.HabitComponent createHabit(String name, String frequency) {
        return new Habit(name, frequency);
    }

    public static HabitSystem.ReminderComponent createReminder(String message) {
        return new Reminder(message);
    }

    public static HabitSystem.TrackableComponent createStreakTracker() {
        return new StreakTracker();
    }

    public static HabitSystem.GamificationComponent createGamification() {
        return new Gamification();
    }

    public static HabitSystem.UserComponent createUser(String name, String email, String password) {
        return new User(name, email, password);
    }
}

