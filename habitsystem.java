interface HabitSystem {
    interface HabitComponent {
        void displayHabit();
    }

    interface ReminderComponent {
        void sendReminder();
    }

    interface TrackableComponent {
        void trackProgress();
    }

    interface UserComponent {
        void authenticateUser();
    }

    interface GamificationComponent {
        void rewardUser();
    }
}
