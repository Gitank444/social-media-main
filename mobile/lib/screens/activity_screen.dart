import 'package:flutter/material.dart';
import '../core/constants.dart';
import '../models/tweet.dart';
import '../services/tweet_service.dart';
import '../widgets/tweet_card.dart';

class ActivityScreen extends StatefulWidget {
  const ActivityScreen({super.key});

  @override
  State<ActivityScreen> createState() => _ActivityScreenState();
}

class _ActivityScreenState extends State<ActivityScreen> {
  final TweetService _tweetService = TweetService();
  List<Tweet> _likedTweets = [];
  bool _isLoading = true;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    _fetchActivity();
  }

  Future<void> _fetchActivity() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    try {
      final list = await _tweetService.getLikedTweets();
      if (mounted) {
        setState(() {
          _likedTweets = list;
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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
        backgroundColor: Colors.black,
        elevation: 0,
        title: const Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Activity',
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold, color: Colors.white),
            ),
            Text('Liked posts', style: TextStyle(fontSize: 12, color: AppColors.textSecondaryDark)),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh_rounded, color: Colors.white),
            onPressed: _fetchActivity,
          ),
        ],
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child: Container(color: AppColors.borderDark, height: 0.5),
        ),
      ),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_isLoading) {
      return const Center(child: CircularProgressIndicator(color: AppColors.twitterBlue));
    }

    if (_errorMessage != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24.0),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Icon(Icons.error_outline_rounded, size: 48, color: AppColors.textSecondaryDark),
              const SizedBox(height: 16),
              Text(
                _errorMessage!,
                textAlign: TextAlign.center,
                style: const TextStyle(color: AppColors.textSecondaryDark),
              ),
              const SizedBox(height: 16),
              ElevatedButton(
                onPressed: _fetchActivity,
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.twitterBlue,
                  textStyle: TextStyle(color: AppColors.textPrimaryDark),
                ),
                child: const Text('Retry'),
              ),
            ],
          ),
        ),
      );
    }

    if (_likedTweets.isEmpty) {
      return RefreshIndicator(
        onRefresh: _fetchActivity,
        color: AppColors.twitterBlue,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          children: const [
            SizedBox(height: 140),
            Center(
              child: Column(
                children: [
                  Icon(Icons.favorite_border_rounded, size: 56, color: AppColors.heartRed),
                  SizedBox(height: 16),
                  Text(
                    'No liked posts yet',
                    style: TextStyle(color: Colors.white, fontSize: 18, fontWeight: FontWeight.bold),
                  ),
                  SizedBox(height: 8),
                  Text(
                    'Tap the heart icon on any post to save it to your Activity.',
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
      onRefresh: _fetchActivity,
      color: AppColors.twitterBlue,
      child: ListView.builder(
        physics: const AlwaysScrollableScrollPhysics(),
        itemCount: _likedTweets.length,
        itemBuilder: (context, index) {
          final tweet = _likedTweets[index];
          return TweetCard(
            tweet: tweet,
            onLikeChanged: () {
              // If unliked, can optionally remove or refresh
            },
            onCommentAdded: () {
              setState(() {});
            },
          );
        },
      ),
    );
  }
}
