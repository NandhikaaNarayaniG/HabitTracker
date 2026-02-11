class Gamification implements HabitSystem.GamificationComponent {
    private int points;

    public Gamification() {
        this.points = 0;
    }

    public void earnPoints(int amount) {
        points += amount;
    }

    @Override
    public void rewardUser() {
        System.out.println("You have earned " + points + " points!");
    }
}
