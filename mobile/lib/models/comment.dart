class Comment {
  final int id;
  final int tweetId;
  final int userId;
  final String username;
  final String displayName;
  final String content;
  final DateTime createdAt;

  Comment({
    required this.id,
    required this.tweetId,
    required this.userId,
    required this.username,
    required this.displayName,
    required this.content,
    required this.createdAt,
  });

  factory Comment.fromJson(Map<String, dynamic> json) {
    return Comment(
      id: json['id'] is int ? json['id'] : int.tryParse(json['id']?.toString() ?? '0') ?? 0,
      tweetId: json['tweet_id'] is int ? json['tweet_id'] : int.tryParse(json['tweet_id']?.toString() ?? '0') ?? 0,
      userId: json['user_id'] is int ? json['user_id'] : int.tryParse(json['user_id']?.toString() ?? '0') ?? 0,
      username: json['username'] ?? 'user',
      displayName: json['display_name'] ?? json['username'] ?? 'User',
      content: json['content'] ?? '',
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at']) ?? DateTime.now()
          : DateTime.now(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'tweet_id': tweetId,
      'user_id': userId,
      'username': username,
      'display_name': displayName,
      'content': content,
      'created_at': createdAt.toIso8601String(),
    };
  }
}
