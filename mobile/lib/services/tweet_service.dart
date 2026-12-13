import 'dart:convert';
import 'package:http/http.dart' as http;
import '../core/constants.dart';
import '../models/comment.dart';
import '../models/tweet.dart';
import '../models/user_reply.dart';
import 'auth_service.dart';

class TweetService {
  final AuthService _authService = AuthService();

  Map<String, String> get _headers {
    final headers = <String, String>{
      'Content-Type': 'application/json',
    };
    if (_authService.isAuthenticated) {
      headers['Authorization'] = 'Bearer ${_authService.token}';
    }
    return headers;
  }

  Future<List<Tweet>> getTweets() async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.tweetsEndpoint}');
    final response = await http.get(url, headers: _headers);

    if (response.statusCode == 200) {
      final List<dynamic> list = jsonDecode(response.body);
      return list.map((item) => Tweet.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load tweets: ${response.statusCode}');
    }
  }

  Future<Tweet> createTweet(String content) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.tweetsEndpoint}');
    final response = await http.post(
      url,
      headers: _headers,
      body: jsonEncode({'content': content}),
    );

    if (response.statusCode == 201 || response.statusCode == 200) {
      return Tweet.fromJson(jsonDecode(response.body));
    } else {
      final err = jsonDecode(response.body);
      throw Exception(err['error'] ?? 'Failed to create tweet');
    }
  }

  Future<bool> toggleLike(int tweetId) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.tweetsEndpoint}/$tweetId/like');
    final response = await http.post(url, headers: _headers);

    if (response.statusCode == 200) {
      final data = jsonDecode(response.body);
      return data['liked'] == true;
    } else {
      throw Exception('Failed to update like status');
    }
  }

  Future<List<Comment>> getComments(int tweetId) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.tweetsEndpoint}/$tweetId/comments');
    final response = await http.get(url, headers: _headers);

    if (response.statusCode == 200) {
      final List<dynamic> list = jsonDecode(response.body);
      return list.map((item) => Comment.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load comments');
    }
  }

  Future<Comment> addComment(int tweetId, String content) async {
    final url = Uri.parse('${ApiConstants.baseUrl}${ApiConstants.tweetsEndpoint}/$tweetId/comments');
    final response = await http.post(
      url,
      headers: _headers,
      body: jsonEncode({'content': content.trim()}),
    );

    if (response.statusCode == 201 || response.statusCode == 200) {
      return Comment.fromJson(jsonDecode(response.body));
    } else {
      final err = jsonDecode(response.body);
      throw Exception(err['error'] ?? 'Failed to add comment');
    }
  }

  Future<List<Tweet>> getLikedTweets() async {
    final url = Uri.parse('${ApiConstants.baseUrl}/tweets/liked');
    final response = await http.get(url, headers: _headers);

    if (response.statusCode == 200) {
      final List<dynamic> list = jsonDecode(response.body);
      return list.map((item) => Tweet.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load activity / liked tweets');
    }
  }

  Future<List<Tweet>> getUserTweets(int userId) async {
    final url = Uri.parse('${ApiConstants.baseUrl}/tweets/user/$userId');
    final response = await http.get(url, headers: _headers);

    if (response.statusCode == 200) {
      final List<dynamic> list = jsonDecode(response.body);
      return list.map((item) => Tweet.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load user tweets');
    }
  }

  Future<List<UserReply>> getUserReplies(int userId) async {
    final url = Uri.parse('${ApiConstants.baseUrl}/tweets/user/$userId/replies');
    final response = await http.get(url, headers: _headers);

    if (response.statusCode == 200) {
      final List<dynamic> list = jsonDecode(response.body);
      return list.map((item) => UserReply.fromJson(item)).toList();
    } else {
      throw Exception('Failed to load user replies');
    }
  }
}
