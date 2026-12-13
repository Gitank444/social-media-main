import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';
import '../core/constants.dart';
import '../models/user.dart';

class AuthService {
  static const String _keyToken = 'auth_token';
  static const String _keyUser = 'auth_user';

  static final AuthService _instance = AuthService._internal();
  factory AuthService() => _instance;
  AuthService._internal();

  User? _currentUser;
  String? _token;

  User? get currentUser => _currentUser;
  String? get token => _token;
  bool get isAuthenticated => _token != null && _token!.isNotEmpty;

  Future<void> init() async {
    final prefs = await SharedPreferences.getInstance();
    _token = prefs.getString(_keyToken);
    final userJson = prefs.getString(_keyUser);
    if (userJson != null) {
      try {
        _currentUser = User.fromJson(jsonDecode(userJson));
      } catch (_) {
        _currentUser = null;
      }
    }
  }

  Future<Map<String, dynamic>> register({
    required String username,
    String email = '',
    required String password,
    required String displayName,
  }) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.registerEndpoint}');
    try {
      final response = await http.post(
        url,
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'username': username.trim(),
          'email': email.trim(),
          'password': password,
          'display_name': displayName.trim().isEmpty ? username.trim() : displayName.trim(),
        }),
      );

      final data = jsonDecode(response.body);

      if (response.statusCode == 200 || response.statusCode == 201) {
        final token = data['token'] as String;
        final user = User.fromJson(data['user']);
        await _saveAuthData(token, user);
        return {'success': true, 'user': user};
      } else {
        return {'success': false, 'error': data['error'] ?? 'Registration failed'};
      }
    } catch (e) {
      return {'success': false, 'error': 'Network error: $e'};
    }
  }

  Future<Map<String, dynamic>> login({
    required String username,
    required String password,
  }) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.loginEndpoint}');
    try {
      final response = await http.post(
        url,
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'username': username.trim(),
          'password': password,
        }),
      );

      final data = jsonDecode(response.body);

      if (response.statusCode == 200) {
        final token = data['token'] as String;
        final user = User.fromJson(data['user']);
        await _saveAuthData(token, user);
        return {'success': true, 'user': user};
      } else {
        return {'success': false, 'error': data['error'] ?? 'Invalid username or password'};
      }
    } catch (e) {
      return {'success': false, 'error': 'Network error: $e'};
    }
  }

  Future<void> _saveAuthData(String token, User user) async {
    _token = token;
    _currentUser = user;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_keyToken, token);
    await prefs.setString(_keyUser, jsonEncode(user.toJson()));
  }

  Future<void> logout() async {
    final currentToken = _token;
    if (currentToken != null && currentToken.isNotEmpty) {
      try {
        final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.logoutEndpoint}');
        await http.post(
          url,
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer $currentToken',
          },
        );
      } catch (_) {
        // Silently handle offline/network errors during logout
      }
    }

    _token = null;
    _currentUser = null;
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyToken);
    await prefs.remove(_keyUser);
  }

  Future<void> logoutAll() async {
    final currentToken = _token;
    if (currentToken != null && currentToken.isNotEmpty) {
      try {
        final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.logoutAllEndpoint}');
        await http.post(
          url,
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer $currentToken',
          },
        );
      } catch (_) {
        // Silently handle offline/network errors during logout
      }
    }

    _token = null;
    _currentUser = null;
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyToken);
    await prefs.remove(_keyUser);
  }

  Future<bool> deleteAccount() async {
    final currentToken = _token;
    var success = false;
    if (currentToken != null && currentToken.isNotEmpty) {
      try {
        final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.deleteAccountEndpoint}');
        final res = await http.delete(
          url,
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer $currentToken',
          },
        );
        success = res.statusCode == 200;
      } catch (_) {
        // Silently handle offline/network errors
      }
    }

    _token = null;
    _currentUser = null;
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyToken);
    await prefs.remove(_keyUser);
    return success;
  }
}
