class Tweet {
  final int id;
  final int userId;
  final String username;
  final String displayName;
  final String content;
  int likesCount;
  int commentsCount;
  bool isLiked;
  final DateTime createdAt;

  Tweet({
    required this.id,
    required this.userId,
    required this.username,
    required this.displayName,
    required this.content,
    required this.likesCount,
    this.commentsCount = 0,
    this.isLiked = false,
    required this.createdAt,
  });

  factory Tweet.fromJson(Map<String, dynamic> json) {
    return Tweet(
      id: json['id'] is int ? json['id'] : int.tryParse(json['id']?.toString() ?? '0') ?? 0,
      userId: json['user_id'] is int ? json['user_id'] : int.tryParse(json['user_id']?.toString() ?? '0') ?? 0,
      username: json['username'] ?? 'anonymous',
      displayName: json['display_name'] ?? json['username'] ?? 'User',
      content: json['content'] ?? '',
      likesCount: json['likes_count'] is int ? json['likes_count'] : int.tryParse(json['likes_count']?.toString() ?? '0') ?? 0,
      commentsCount: json['comments_count'] is int ? json['comments_count'] : int.tryParse(json['comments_count']?.toString() ?? '0') ?? 0,
      isLiked: json['is_liked'] == true,
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at']) ?? DateTime.now()
          : DateTime.now(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'user_id': userId,
      'username': username,
      'display_name': displayName,
      'content': content,
      'likes_count': likesCount,
      'comments_count': commentsCount,
      'is_liked': isLiked,
      'created_at': createdAt.toIso8601String(),
    };
  }
}
