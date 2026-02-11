class Reminder implements HabitSystem.ReminderComponent {
    private String message;

    public Reminder(String message) {
        this.message = message;
    }

    @Override
    public void sendReminder() {
        System.out.println("Reminder: " + message);
    }
}
