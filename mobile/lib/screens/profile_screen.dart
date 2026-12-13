import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../core/constants.dart';
import '../models/tweet.dart';
import '../models/user.dart';
import '../models/user_reply.dart';
import '../services/auth_service.dart';
import '../services/tweet_service.dart';
import '../widgets/comments_sheet.dart';
import '../widgets/tweet_card.dart';

class ProfileScreen extends StatefulWidget {
  final User? user;

  const ProfileScreen({super.key, this.user});

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> with SingleTickerProviderStateMixin {
  final AuthService _authService = AuthService();
  final TweetService _tweetService = TweetService();

  late TabController _tabController;
  late User _profileUser;

  List<Tweet> _userTweets = [];
  List<UserReply> _userReplies = [];

  bool _isLoadingTweets = true;
  bool _isLoadingReplies = true;
  String? _tweetsError;
  String? _repliesError;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    _profileUser = widget.user ??
        _authService.currentUser ??
        User(id: 0, username: 'user', email: '', displayName: 'User');

    _fetchUserTweets();
    _fetchUserReplies();
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  Future<void> _fetchUserTweets() async {
    setState(() {
      _isLoadingTweets = true;
      _tweetsError = null;
    });

    try {
      final list = await _tweetService.getUserTweets(_profileUser.id);
      if (mounted) {
        setState(() {
          _userTweets = list;
          _isLoadingTweets = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _tweetsError = e.toString().replaceFirst('Exception: ', '');
          _isLoadingTweets = false;
        });
      }
    }
  }

  Future<void> _fetchUserReplies() async {
    setState(() {
      _isLoadingReplies = true;
      _repliesError = null;
    });

    try {
      final list = await _tweetService.getUserReplies(_profileUser.id);
      if (mounted) {
        setState(() {
          _userReplies = list;
          _isLoadingReplies = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _repliesError = e.toString().replaceFirst('Exception: ', '');
          _isLoadingReplies = false;
        });
      }
    }
  }

  String _formatJoinDate(DateTime? dt) {
    if (dt == null) return 'Joined recently';
    return 'Joined ${DateFormat('MMMM yyyy').format(dt)}';
  }

  String _formatTimestamp(DateTime dt) {
    final diff = DateTime.now().difference(dt);
    if (diff.inSeconds < 60) return '${diff.inSeconds}s';
    if (diff.inMinutes < 60) return '${diff.inMinutes}m';
    if (diff.inHours < 24) return '${diff.inHours}h';
    return DateFormat('MMM d').format(dt);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.black,
      body: NestedScrollView(
        headerSliverBuilder: (context, innerBoxIsScrolled) {
          return [
            SliverAppBar(
              expandedHeight: 140,
              pinned: true,
              backgroundColor: Colors.black,
              flexibleSpace: FlexibleSpaceBar(
                background: Container(
                  decoration: const BoxDecoration(
                    gradient: LinearGradient(
                      colors: [Color(0xFF1D9BF0), Color(0xFF0C243B)],
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                    ),
                  ),
                ),
              ),
            ),
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 16.0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    // Avatar & Edit profile button row
                    const SizedBox(height: 12),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        CircleAvatar(
                          radius: 38,
                          backgroundColor: Colors.black,
                          child: CircleAvatar(
                            radius: 34,
                            backgroundColor: AppColors.twitterBlue,
                            child: Text(
                              _profileUser.displayName.isNotEmpty
                                  ? _profileUser.displayName[0].toUpperCase()
                                  : '?',
                              style: const TextStyle(
                                color: Colors.white,
                                fontSize: 32,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ),
                        ),
                        OutlinedButton(
                          onPressed: () {},
                          style: OutlinedButton.styleFrom(
                            foregroundColor: Colors.white,
                            side: const BorderSide(color: AppColors.borderDark),
                            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
                            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
                          ),
                          child: const Text('Edit profile', style: TextStyle(fontWeight: FontWeight.bold)),
                        ),
                      ],
                    ),
                    const SizedBox(height: 12),

                    // User Details
                    Text(
                      _profileUser.displayName,
                      style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold, color: Colors.white),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      '@${_profileUser.username}',
                      style: const TextStyle(fontSize: 14, color: AppColors.textSecondaryDark),
                    ),
                    if (_profileUser.bio.isNotEmpty) ...[
                      const SizedBox(height: 10),
                      Text(_profileUser.bio, style: const TextStyle(fontSize: 14, color: Colors.white)),
                    ],
                    const SizedBox(height: 12),

                    // Join Date
                    Row(
                      children: [
                        const Icon(Icons.calendar_month_outlined, size: 16, color: AppColors.textSecondaryDark),
                        const SizedBox(width: 6),
                        Text(
                          _formatJoinDate(_profileUser.createdAt),
                          style: const TextStyle(color: AppColors.textSecondaryDark, fontSize: 13),
                        ),
                      ],
                    ),
                    const SizedBox(height: 14),

                    // Stats
                    Row(
                      children: [
                        Text('${_userTweets.length}', style: const TextStyle(fontWeight: FontWeight.bold, color: Colors.white)),
                        const SizedBox(width: 4),
                        const Text('Posts', style: TextStyle(color: AppColors.textSecondaryDark)),
                        const SizedBox(width: 18),
                        Text('${_userReplies.length}', style: const TextStyle(fontWeight: FontWeight.bold, color: Colors.white)),
                        const SizedBox(width: 4),
                        const Text('Replies', style: TextStyle(color: AppColors.textSecondaryDark)),
                      ],
                    ),
                    const SizedBox(height: 12),
                  ],
                ),
              ),
            ),
            SliverAppBar(
              pinned: true,
              primary: false,
              automaticallyImplyLeading: false,
              backgroundColor: Colors.black,
              toolbarHeight: 0,
              bottom: TabBar(
                controller: _tabController,
                indicatorColor: AppColors.twitterBlue,
                indicatorWeight: 3,
                labelColor: Colors.white,
                unselectedLabelColor: AppColors.textSecondaryDark,
                dividerColor: AppColors.borderDark,
                dividerHeight: 0.8,
                labelStyle: const TextStyle(fontWeight: FontWeight.bold, fontSize: 15),
                tabs: const [
                  Tab(text: 'Posts'),
                  Tab(text: 'Replies'),
                ],
              ),
            ),
          ];
        },
        body: TabBarView(
          controller: _tabController,
          children: [
            _buildPostsTab(),
            _buildRepliesTab(),
          ],
        ),
      ),
    );
  }

  Widget _buildPostsTab() {
    if (_isLoadingTweets) {
      return const Center(child: CircularProgressIndicator(color: AppColors.twitterBlue));
    }

    if (_tweetsError != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24.0),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(_tweetsError!, style: const TextStyle(color: AppColors.textSecondaryDark)),
              const SizedBox(height: 12),
              ElevatedButton(
                onPressed: _fetchUserTweets,
                style: ElevatedButton.styleFrom(backgroundColor: AppColors.twitterBlue),
                child: const Text('Retry'),
              ),
            ],
          ),
        ),
      );
    }

    if (_userTweets.isEmpty) {
      return RefreshIndicator(
        onRefresh: _fetchUserTweets,
        color: AppColors.twitterBlue,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          children: const [
            SizedBox(height: 80),
            Center(
              child: Column(
                children: [
                  Icon(Icons.edit_note_rounded, size: 48, color: AppColors.textSecondaryDark),
                  SizedBox(height: 12),
                  Text(
                    'No posts yet',
                    style: TextStyle(color: Colors.white, fontSize: 18, fontWeight: FontWeight.bold),
                  ),
                  SizedBox(height: 6),
                  Text(
                    'When you post tweets, they will show up here.',
                    textAlign: TextAlign.center,
                    style: TextStyle(color: AppColors.textSecondaryDark, fontSize: 14),
                  ),
                ],
              ),
            ),
          ],
        ),
      );
    }

    return RefreshIndicator(
      onRefresh: _fetchUserTweets,
      color: AppColors.twitterBlue,
      child: ListView.builder(
        padding: EdgeInsets.zero,
        itemCount: _userTweets.length,
        itemBuilder: (context, index) {
          final tweet = _userTweets[index];
          return TweetCard(
            tweet: tweet,
            onLikeChanged: () {},
            onCommentAdded: () {
              setState(() {});
            },
          );
        },
      ),
    );
  }

  Widget _buildRepliesTab() {
    if (_isLoadingReplies) {
      return const Center(child: CircularProgressIndicator(color: AppColors.twitterBlue));
    }

    if (_repliesError != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24.0),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(_repliesError!, style: const TextStyle(color: AppColors.textSecondaryDark)),
              const SizedBox(height: 12),
              ElevatedButton(
                onPressed: _fetchUserReplies,
                style: ElevatedButton.styleFrom(backgroundColor: AppColors.twitterBlue),
                child: const Text('Retry'),
              ),
            ],
          ),
        ),
      );
    }

    if (_userReplies.isEmpty) {
      return RefreshIndicator(
        onRefresh: _fetchUserReplies,
        color: AppColors.twitterBlue,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          children: const [
            SizedBox(height: 80),
            Center(
              child: Column(
                children: [
                  Icon(Icons.chat_bubble_outline_rounded, size: 48, color: AppColors.textSecondaryDark),
                  SizedBox(height: 12),
                  Text(
                    'No replies yet',
                    style: TextStyle(color: Colors.white, fontSize: 18, fontWeight: FontWeight.bold),
                  ),
                  SizedBox(height: 6),
                  Text(
                    'Replies you make to any tweet will show up here.',
                    textAlign: TextAlign.center,
                    style: TextStyle(color: AppColors.textSecondaryDark, fontSize: 14),
                  ),
                ],
              ),
            ),
          ],
        ),
      );
    }

    return RefreshIndicator(
      onRefresh: _fetchUserReplies,
      color: AppColors.twitterBlue,
      child: ListView.separated(
        padding: EdgeInsets.zero,
        itemCount: _userReplies.length,
        separatorBuilder: (_, _) => const Divider(height: 1, color: AppColors.borderDark),
        itemBuilder: (context, index) {
          final item = _userReplies[index];
          final comment = item.comment;
          final parent = item.parentTweet;

          return InkWell(
            onTap: () {
              showModalBottomSheet(
                context: context,
                isScrollControlled: true,
                backgroundColor: Colors.transparent,
                builder: (ctx) => CommentsSheet(
                  tweet: parent,
                  onCommentAdded: () {
                    _fetchUserReplies();
                  },
                ),
              );
            },
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16.0, vertical: 12.0),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  CircleAvatar(
                    radius: 20,
                    backgroundColor: AppColors.twitterBlue.withValues(alpha: 0.15),
                    child: Text(
                      comment.displayName.isNotEmpty ? comment.displayName[0].toUpperCase() : '?',
                      style: const TextStyle(color: AppColors.twitterBlue, fontWeight: FontWeight.bold),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        // Author header & timestamp
                        Row(
                          children: [
                            Text(
                              comment.displayName,
                              style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 15),
                            ),
                            const SizedBox(width: 4),
                            Text(
                              '@${comment.username}',
                              style: const TextStyle(color: AppColors.textSecondaryDark, fontSize: 14),
                            ),
                            const SizedBox(width: 4),
                            const Text('·', style: TextStyle(color: AppColors.textSecondaryDark)),
                            const SizedBox(width: 4),
                            Text(
                              _formatTimestamp(comment.createdAt),
                              style: const TextStyle(color: AppColors.textSecondaryDark, fontSize: 14),
                            ),
                          ],
                        ),

                        // Replying to @handle
                        Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4.0),
                          child: RichText(
                            text: TextSpan(
                              style: const TextStyle(fontSize: 13, color: AppColors.textSecondaryDark),
                              children: [
                                const TextSpan(text: 'Replying to '),
                                TextSpan(
                                  text: '@${parent.username}',
                                  style: const TextStyle(color: AppColors.twitterBlue, fontWeight: FontWeight.w600),
                                ),
                              ],
                            ),
                          ),
                        ),

                        // Reply text
                        Text(
                          comment.content,
                          style: const TextStyle(fontSize: 15, height: 1.3),
                        ),
                        const SizedBox(height: 10),

                        // Original Parent Tweet preview box
                        Container(
                          padding: const EdgeInsets.all(10),
                          decoration: BoxDecoration(
                            color: AppColors.cardDark,
                            borderRadius: BorderRadius.circular(10),
                            border: Border.all(color: AppColors.borderDark, width: 0.8),
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Text(
                                    parent.displayName,
                                    style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12),
                                  ),
                                  const SizedBox(width: 4),
                                  Text(
                                    '@${parent.username}',
                                    style: const TextStyle(color: AppColors.textSecondaryDark, fontSize: 11),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 4),
                              Text(
                                parent.content,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: const TextStyle(fontSize: 13, color: Colors.white70),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}
