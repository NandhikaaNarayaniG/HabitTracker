import java.util.HashMap;
import java.util.Map;

class User implements HabitSystem.UserComponent {
    private String name;
    private static Map<String, String> userDatabase = new HashMap<>();

    public User(String name, String email, String password) {
        this.name = name;
        userDatabase.put(email, password);
    }

    @Override
    public void authenticateUser() {
        System.out.println(name + " authenticated successfully!");
    }

    public static boolean login(String email, String password) {
        return userDatabase.containsKey(email) && userDatabase.get(email).equals(password);
    }
}

