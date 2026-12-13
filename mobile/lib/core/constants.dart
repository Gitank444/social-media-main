import 'package:flutter/material.dart';

class ApiConstants {
  // Deployed VM server IP & Port
  static const String serverHost = '119.82.106.155';
  static const String serverPort = '8080';

  static String get baseUrl => 'http://$serverHost:$serverPort/api';

  static const String registerEndpoint = '/auth/register';
  static const String loginEndpoint = '/auth/login';
  static const String logoutEndpoint = '/auth/logout';
  static const String logoutAllEndpoint = '/auth/logout-all';
  static const String deleteAccountEndpoint = '/auth/me';
  static const String meEndpoint = '/auth/me';
  static const String tweetsEndpoint = '/tweets';
}

class AppColors {
  static const twitterBlue = Color(0xFF1D9BF0);
  static const backgroundDark = Color(0xFF000000);
  static const cardDark = Color(0xFF16181C);
  static const borderDark = Color(0xFF2F3336);
  static const textPrimaryDark = Color(0xFFE7E9EA);
  static const textSecondaryDark = Color(0xFF71767B);
  static const heartRed = Color(0xFFF91880);
}
