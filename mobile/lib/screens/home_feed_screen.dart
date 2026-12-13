import 'package:flutter/material.dart';
import '../core/constants.dart';
import '../models/tweet.dart';
import '../services/auth_service.dart';
import '../services/tweet_service.dart';
import '../widgets/tweet_card.dart';
import 'activity_screen.dart';
import 'compose_tweet_screen.dart';
import 'login_screen.dart';
import 'profile_screen.dart';

class HomeFeedScreen extends StatefulWidget {
  const HomeFeedScreen({super.key});

  @override
  State<HomeFeedScreen> createState() => _HomeFeedScreenState();
}

class _HomeFeedScreenState extends State<HomeFeedScreen> {
  final TweetService _tweetService = TweetService();
  final AuthService _authService = AuthService();
  final GlobalKey<ScaffoldState> _scaffoldKey = GlobalKey<ScaffoldState>();

  List<Tweet> _tweets = [];
  bool _isLoading = true;
  String? _errorMessage;
  int _currentNavIndex = 0;

  @override
  void initState() {
    super.initState();
    _fetchTweets();
  }

  Future<void> _fetchTweets() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      final list = await _tweetService.getTweets();
      if (mounted) {
        setState(() {
          _tweets = list;
          _isLoading = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _errorMessage = e.toString().replaceFirst('Exception: ', '');
          _isLoading = false;
        });
      }
    }
  }

  Future<void> _handleLogout() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.cardDark,
        title: const Text('Log out of Social?', style: TextStyle(color: Colors.white)),
        content: const Text(
          'You can always log back in at any time.',
          style: TextStyle(color: AppColors.textSecondaryDark),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel', style: TextStyle(color: Colors.white)),
          ),
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Log out', style: TextStyle(color: Colors.redAccent)),
          ),
        ],
      ),
    );

    if (confirmed == true) {
      await _authService.logout();
      if (mounted) {
        Navigator.of(context).pushAndRemoveUntil(
          MaterialPageRoute(builder: (_) => const LoginScreen()),
          (route) => false,
        );
      }
    }
  }

  Future<void> _handleDeleteAccount() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.cardDark,
        title: const Text('Delete Account?', style: TextStyle(color: Colors.white, fontWeight: FontWeight.bold)),
        content: const Text(
          'This will permanently delete your account. All your tweets, replies, and likes will be permanently removed from all timelines.',
          style: TextStyle(color: AppColors.textSecondaryDark),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel', style: TextStyle(color: Colors.white70)),
          ),
          ElevatedButton(
            style: ElevatedButton.styleFrom(backgroundColor: Colors.redAccent),
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Delete', style: TextStyle(color: Colors.white, fontWeight: FontWeight.bold)),
          ),
        ],
      ),
    );

    if (confirmed == true && mounted) {
      showDialog(
        context: context,
        barrierDismissible: false,
        builder: (_) => const Center(
          child: CircularProgressIndicator(color: AppColors.twitterBlue),
        ),
      );

      await _authService.deleteAccount();

      if (mounted) {
        Navigator.of(context).pushAndRemoveUntil(
          MaterialPageRoute(builder: (_) => const LoginScreen()),
          (route) => false,
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final user = _authService.currentUser;

    return Scaffold(
      key: _scaffoldKey,
      backgroundColor: Colors.black,
      drawer: Drawer(
        backgroundColor: AppColors.cardDark,
        child: SafeArea(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.all(20.0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    CircleAvatar(
                      radius: 26,
                      backgroundColor: AppColors.twitterBlue.withValues(alpha: 0.2),
                      child: Text(
                        (user?.displayName.isNotEmpty == true)
                            ? user!.displayName[0].toUpperCase()
                            : '?',
                        style: const TextStyle(
                          color: AppColors.twitterBlue,
                          fontWeight: FontWeight.bold,
                          fontSize: 22,
                        ),
                      ),
                    ),
                    const SizedBox(height: 12),
                    Text(
                      user?.displayName ?? 'Anonymous',
                      style: const TextStyle(
                        color: Colors.white,
                        fontWeight: FontWeight.bold,
                        fontSize: 18,
                      ),
                    ),
                    Text(
                      '@${user?.username ?? "user"}',
                      style: const TextStyle(
                        color: AppColors.textSecondaryDark,
                        fontSize: 14,
                      ),
                    ),
                    if (user?.email != null && user!.email.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Text(
                        user.email,
                        style: const TextStyle(
                          color: AppColors.textSecondaryDark,
                          fontSize: 13,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const Divider(color: AppColors.borderDark, height: 1),
              ListTile(
                leading: const Icon(Icons.person_outline, color: Colors.white),
                title: const Text('Profile', style: TextStyle(color: Colors.white)),
                onTap: () {
                  Navigator.of(context).pop();
                  Navigator.of(context).push(
                    MaterialPageRoute(builder: (_) => const ProfileScreen()),
                  );
                },
              ),
              ListTile(
                leading: const Icon(Icons.favorite_border_rounded, color: Colors.white),
                title: const Text('Activity', style: TextStyle(color: Colors.white)),
                subtitle: const Text('Liked posts', style: TextStyle(color: AppColors.textSecondaryDark, fontSize: 12)),
                onTap: () {
                  Navigator.of(context).pop();
                  Navigator.of(context).push(
                    MaterialPageRoute(builder: (_) => const ActivityScreen()),
                  );
                },
              ),
              ListTile(
                leading: const Icon(Icons.settings_outlined, color: Colors.white),
                title: const Text('Settings', style: TextStyle(color: Colors.white)),
                onTap: () => Navigator.of(context).pop(),
              ),
              const Spacer(),
              const Divider(color: AppColors.borderDark, height: 1),
              ListTile(
                leading: const Icon(Icons.delete_forever_outlined, color: Colors.redAccent),
                title: const Text('Delete Account', style: TextStyle(color: Colors.redAccent)),
                onTap: () {
                  Navigator.of(context).pop();
                  _handleDeleteAccount();
                },
              ),
              ListTile(
                leading: const Icon(Icons.logout, color: Colors.white70),
                title: const Text('Log out', style: TextStyle(color: Colors.white70)),
                onTap: () {
                  Navigator.of(context).pop();
                  _handleLogout();
                },
              ),
              const SizedBox(height: 8),
            ],
          ),
        ),
      ),
      appBar: AppBar(
        backgroundColor: Colors.black,
        elevation: 0,
        leading: IconButton(
          icon: CircleAvatar(
            radius: 16,
            backgroundColor: AppColors.twitterBlue.withValues(alpha: 0.2),
            child: Text(
              (user?.displayName.isNotEmpty == true)
                  ? user!.displayName[0].toUpperCase()
                  : '?',
              style: const TextStyle(
                color: AppColors.twitterBlue,
                fontSize: 14,
                fontWeight: FontWeight.bold,
              ),
            ),
          ),
          onPressed: () => _scaffoldKey.currentState?.openDrawer(),
        ),
        centerTitle: true,
        title: const Icon(
          Icons.flutter_dash,
          size: 28,
          color: AppColors.twitterBlue,
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.auto_awesome_outlined, color: Colors.white),
            onPressed: _fetchTweets,
          ),
        ],
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child: Container(color: AppColors.borderDark, height: 0.5),
        ),
      ),
      body: _buildBody(),
      floatingActionButton: FloatingActionButton(
        onPressed: () async {
          final posted = await Navigator.of(context).push<bool>(
            MaterialPageRoute(builder: (_) => const ComposeTweetScreen()),
          );
          if (posted == true) {
            _fetchTweets();
          }
        },
        backgroundColor: AppColors.twitterBlue,
        child: const Icon(Icons.add, color: Colors.white, size: 28),
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _currentNavIndex,
        onDestinationSelected: (idx) => setState(() => _currentNavIndex = idx),
        backgroundColor: Colors.black,
        indicatorColor: Colors.transparent,
        destinations: const [
          NavigationDestination(
            icon: Icon(Icons.home_outlined, color: AppColors.textSecondaryDark),
            selectedIcon: Icon(Icons.home, color: Colors.white),
            label: '',
          ),
          NavigationDestination(
            icon: Icon(Icons.search, color: AppColors.textSecondaryDark),
            selectedIcon: Icon(Icons.search, color: Colors.white),
            label: '',
          ),
          NavigationDestination(
            icon: Icon(Icons.notifications_outlined, color: AppColors.textSecondaryDark),
            selectedIcon: Icon(Icons.notifications, color: Colors.white),
            label: '',
          ),
          NavigationDestination(
            icon: Icon(Icons.mail_outline, color: AppColors.textSecondaryDark),
            selectedIcon: Icon(Icons.mail, color: Colors.white),
            label: '',
          ),
        ],
      ),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return const Center(
        child: CircularProgressIndicator(color: AppColors.twitterBlue),
      );
    }

    if (_errorMessage != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24.0),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Icon(Icons.wifi_off_rounded, size: 48, color: AppColors.textSecondaryDark),
              const SizedBox(height: 16),
              const Text(
                'Could not load posts',
                style: TextStyle(color: Colors.white, fontSize: 18, fontWeight: FontWeight.bold),
              ),
              const SizedBox(height: 8),
              Text(
                _errorMessage!,
                textAlign: TextAlign.center,
                style: const TextStyle(color: AppColors.textSecondaryDark, fontSize: 14),
              ),
              const SizedBox(height: 20),
              ElevatedButton(
                onPressed: _fetchTweets,
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.twitterBlue,
                  foregroundColor: Colors.white,
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
                ),
                child: const Text('Retry'),
              ),
            ],
          ),
        ),
      );
    }

    if (_tweets.isEmpty) {
      return RefreshIndicator(
        onRefresh: _fetchTweets,
        color: AppColors.twitterBlue,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          children: const [
            SizedBox(height: 120),
            Center(
              child: Column(
                children: [
                  Icon(Icons.chat_bubble_outline, size: 48, color: AppColors.textSecondaryDark),
                  SizedBox(height: 16),
                  Text(
                    'No posts yet',
                    style: TextStyle(color: Colors.white, fontSize: 20, fontWeight: FontWeight.bold),
                  ),
                  SizedBox(height: 8),
                  Text(
                    'Be the first to share what is happening!',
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
      onRefresh: _fetchTweets,
      color: AppColors.twitterBlue,
      child: ListView.builder(
        physics: const AlwaysScrollableScrollPhysics(),
        itemCount: _tweets.length,
        itemBuilder: (context, index) {
          final tweet = _tweets[index];
          return TweetCard(
            tweet: tweet,
            onLikeChanged: () {},
            onCommentAdded: () => setState(() {}),
          );
        },
      ),
    );
  }
}
