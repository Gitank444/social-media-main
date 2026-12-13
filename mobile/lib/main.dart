import 'package:flutter/material.dart';
import 'core/constants.dart';
import 'screens/home_feed_screen.dart';
import 'screens/login_screen.dart';
import 'services/auth_service.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final authService = AuthService();
  await authService.init();

  runApp(SocialApp(isLoggedIn: authService.isAuthenticated));
}

class SocialApp extends StatelessWidget {
  final bool isLoggedIn;

  const SocialApp({super.key, required this.isLoggedIn});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Social Media App',
      debugShowCheckedModeBanner: false,
      themeMode: ThemeMode.dark,
      theme: ThemeData(
        brightness: Brightness.light,
        scaffoldBackgroundColor: Colors.white,
        primaryColor: AppColors.twitterBlue,
        colorScheme: ColorScheme.fromSeed(
          seedColor: AppColors.twitterBlue,
          brightness: Brightness.light,
        ),
        useMaterial3: true,
      ),
      darkTheme: ThemeData(
        brightness: Brightness.dark,
        scaffoldBackgroundColor: Colors.black,
        primaryColor: AppColors.twitterBlue,
        colorScheme: const ColorScheme.dark(
          primary: AppColors.twitterBlue,
          surface: AppColors.cardDark,
          onSurface: AppColors.textPrimaryDark,
        ),
        appBarTheme: const AppBarTheme(
          backgroundColor: Colors.black,
          foregroundColor: Colors.white,
        ),
        useMaterial3: true,
      ),
      home: isLoggedIn ? const HomeFeedScreen() : const LoginScreen(),
    );
  }
}
