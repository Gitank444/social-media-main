class PasswordValidator {
  static const int minLength = 8;

  static bool hasMinLength(String password) => password.length >= minLength;
  static bool hasLetter(String password) => password.contains(RegExp(r'[a-zA-Z]'));
  static bool hasDigit(String password) => password.contains(RegExp(r'[0-9]'));
  static bool hasSpecialChar(String password) =>
      password.contains(RegExp(r'[!@#$%^&*(),.?":{}|<>_\-+=\\/\[\]~`]'));

  /// Returns null if password is valid, or an error message if invalid.
  static String? validate(String? password) {
    if (password == null || password.isEmpty) {
      return 'Password is required';
    }
    if (!hasMinLength(password)) {
      return 'Password must be at least $minLength characters';
    }
    if (!hasLetter(password)) {
      return 'Password must contain at least one letter';
    }
    if (!hasDigit(password)) {
      return 'Password must contain at least one number';
    }
    if (!hasSpecialChar(password)) {
      return 'Password must contain at least one special symbol';
    }
    return null;
  }
}
