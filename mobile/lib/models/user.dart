class User {
  final int id;
  final String username;
  final String email;
  final String displayName;
  final String bio;
  final DateTime? createdAt;

  User({
    required this.id,
    required this.username,
    required this.email,
    required this.displayName,
    this.bio = '',
    this.createdAt,
  });

  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'] is int ? json['id'] : int.tryParse(json['id']?.toString() ?? '0') ?? 0,
      username: json['username'] ?? '',
      email: json['email'] ?? '',
      displayName: json['display_name'] ?? json['username'] ?? '',
      bio: json['bio'] ?? '',
      createdAt: json['created_at'] != null ? DateTime.tryParse(json['created_at']) : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'username': username,
      'email': email,
      'display_name': displayName,
      'bio': bio,
      'created_at': createdAt?.toIso8601String(),
    };
  }
}
