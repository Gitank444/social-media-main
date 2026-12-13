import 'comment.dart';
import 'tweet.dart';

class UserReply {
  final Comment comment;
  final Tweet parentTweet;

  UserReply({
    required this.comment,
    required this.parentTweet,
  });

  factory UserReply.fromJson(Map<String, dynamic> json) {
    return UserReply(
      comment: Comment.fromJson(json['comment']),
      parentTweet: Tweet.fromJson(json['parent_tweet']),
    );
  }
}
