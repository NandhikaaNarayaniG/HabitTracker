class StreakTracker implements HabitSystem.TrackableComponent {
    private int streak;

    public StreakTracker() {
        this.streak = 0;
    }

    public void incrementStreak() {
        streak++;
    }

    public void resetStreak() {
        streak = 0;
    }

    @Override
    public void trackProgress() {
        System.out.println("Current Streak: " + streak + " days");
    }
}

