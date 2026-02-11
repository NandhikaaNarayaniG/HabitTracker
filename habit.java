class Habit implements HabitSystem.HabitComponent {
    private String habitName;
    private String frequency;

    public Habit(String habitName, String frequency) {
        this.habitName = habitName;
        this.frequency = frequency;
    }

    @Override
    public void displayHabit() {
        System.out.println("Habit: " + habitName + " | Frequency: " + frequency);
    }
}
