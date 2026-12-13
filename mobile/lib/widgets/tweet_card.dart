import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../core/constants.dart';
import '../models/tweet.dart';
import '../services/tweet_service.dart';
import 'comments_sheet.dart';

class TweetCard extends StatefulWidget {
  final Tweet tweet;
  final VoidCallback? onLikeChanged;
  final VoidCallback? onCommentAdded;

  const TweetCard({
    super.key,
    required this.tweet,
    this.onLikeChanged,
    this.onCommentAdded,
  });

  @override
  State<TweetCard> createState() => _TweetCardState();
}

class _TweetCardState extends State<TweetCard> {
  final TweetService _tweetService = TweetService();
  bool _isLiking = false;

  String _formatTimestamp(DateTime dt) {
    final now = DateTime.now();
    final diff = now.difference(dt);

    if (diff.inSeconds < 60) return '${diff.inSeconds}s';
    if (diff.inMinutes < 60) return '${diff.inMinutes}m';
    if (diff.inHours < 24) return '${diff.inHours}h';
    if (diff.inDays < 7) return '${diff.inDays}d';
    return DateFormat('MMM d').format(dt);
  }

  Future<void> _handleLike() async {
    if (_isLiking) return;
    setState(() {
      _isLiking = true;
      // Optimistic update
      widget.tweet.isLiked = !widget.tweet.isLiked;
      widget.tweet.likesCount += widget.tweet.isLiked ? 1 : -1;
    });

    try {
      final liked = await _tweetService.toggleLike(widget.tweet.id);
      if (mounted) {
        setState(() {
          widget.tweet.isLiked = liked;
        });
        widget.onLikeChanged?.call();
      }
    } catch (_) {
      // Revert if error
      if (mounted) {
        setState(() {
          widget.tweet.isLiked = !widget.tweet.isLiked;
          widget.tweet.likesCount += widget.tweet.isLiked ? 1 : -1;
        });
      }
    } finally {
      if (mounted) {
        setState(() => _isLiking = false);
      }
    }
  }

  void _openComments() {
    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.transparent,
      builder: (ctx) => CommentsSheet(
        tweet: widget.tweet,
        onCommentAdded: () {
          setState(() {});
          widget.onCommentAdded?.call();
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final isDark = theme.brightness == Brightness.dark;

    return InkWell(
      onTap: _openComments,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        decoration: BoxDecoration(
          border: Border(
            bottom: BorderSide(
              color: isDark ? AppColors.borderDark : Colors.grey.shade200,
              width: 0.8,
            ),
          ),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Avatar
            CircleAvatar(
              radius: 20,
              backgroundColor: AppColors.twitterBlue.withValues(alpha: 0.15),
              child: Text(
                widget.tweet.displayName.isNotEmpty
                    ? widget.tweet.displayName[0].toUpperCase()
                    : '?',
                style: const TextStyle(
                  color: AppColors.twitterBlue,
                  fontWeight: FontWeight.bold,
                  fontSize: 16,
                ),
              ),
            ),
            const SizedBox(width: 12),

            // Content body
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  // Header (Name, @handle, time)
                  Row(
                    children: [
                      Flexible(
                        child: Text(
                          widget.tweet.displayName,
                          style: const TextStyle(
                            fontWeight: FontWeight.w700,
                            fontSize: 15,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      const SizedBox(width: 4),
                      Flexible(
                        child: Text(
                          '@${widget.tweet.username}',
                          style: TextStyle(
                            color: isDark ? AppColors.textSecondaryDark : Colors.grey.shade600,
                            fontSize: 14,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 4),
                        child: Text(
                          '·',
                          style: TextStyle(
                            color: isDark ? AppColors.textSecondaryDark : Colors.grey.shade600,
                          ),
                        ),
                      ),
                      Text(
                        _formatTimestamp(widget.tweet.createdAt),
                        style: TextStyle(
                          color: isDark ? AppColors.textSecondaryDark : Colors.grey.shade600,
                          fontSize: 14,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 6),

                  // Tweet text
                  Text(
                    widget.tweet.content,
                    style: const TextStyle(
                      fontSize: 15,
                      height: 1.35,
                    ),
                  ),
                  const SizedBox(height: 12),

                  // Action Bar (Comments & Like buttons only)
                  Row(
                    children: [
                      // Comment / Reply button
                      _buildActionButton(
                        icon: Icons.chat_bubble_outline_rounded,
                        label: widget.tweet.commentsCount > 0 ? '${widget.tweet.commentsCount}' : '',
                        color: isDark ? AppColors.textSecondaryDark : Colors.grey.shade600,
                        onTap: _openComments,
                      ),
                      const SizedBox(width: 36),

                      // Like button
                      _buildActionButton(
                        icon: widget.tweet.isLiked ? Icons.favorite_rounded : Icons.favorite_border_rounded,
                        label: widget.tweet.likesCount > 0 ? '${widget.tweet.likesCount}' : '',
                        color: widget.tweet.isLiked ? AppColors.heartRed : (isDark ? AppColors.textSecondaryDark : Colors.grey.shade600),
                        onTap: _handleLike,
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildActionButton({
    required IconData icon,
    required String label,
    required Color color,
    required VoidCallback onTap,
  }) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(20),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
        child: Row(
          children: [
            Icon(icon, size: 17, color: color),
            if (label.isNotEmpty) ...[
              const SizedBox(width: 5),
              Text(
                label,
                style: TextStyle(color: color, fontSize: 13),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
