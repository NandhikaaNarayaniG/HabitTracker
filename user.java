import java.util.*;


public class user {
    public static void main(String[] args) {
        Scanner scanner = new Scanner(System.in);

        // User Registration
        System.out.println("Register - Enter Name, Email, and Password:");
        String name = scanner.nextLine();
        String email = scanner.nextLine();
        String password = scanner.nextLine();
        HabitSystem.UserComponent user = HabitFactory.createUser(name, email, password);

        // Login
        System.out.println("Login - Enter Email and Password:");
        String loginEmail = scanner.nextLine();
        String loginPassword = scanner.nextLine();
        scanner.close();

        if (!User.login(loginEmail, loginPassword)) {
            System.out.println("Login failed!");
            return;
        }
        
        user.authenticateUser();

        // Creating Habit Components
        HabitSystem.HabitComponent habit = HabitFactory.createHabit("Exercise", "Daily");
        HabitSystem.ReminderComponent reminder = HabitFactory.createReminder("Workout at 7 AM");
        HabitSystem.TrackableComponent streakTracker = HabitFactory.createStreakTracker();
        HabitSystem.GamificationComponent gamification = HabitFactory.createGamification();

        // Display Habit and Reminder
        habit.displayHabit();
        reminder.sendReminder();

        // Track Progress
        ((StreakTracker) streakTracker).incrementStreak();
        streakTracker.trackProgress();

        // Reward System
        ((Gamification) gamification).earnPoints(10);
        gamification.rewardUser();
        
    }
    
}
