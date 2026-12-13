import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mobile/main.dart';
import 'package:mobile/models/user.dart';
import 'package:mobile/screens/profile_screen.dart';

void main() {
  testWidgets('App smoke test', (WidgetTester tester) async {
    await tester.pumpWidget(const SocialApp(isLoggedIn: false));
    expect(find.text('Happening now'), findsOneWidget);
    expect(find.text('Log in'), findsOneWidget);
  });

  testWidgets('ProfileScreen renders and performs layout without errors', (WidgetTester tester) async {
    final testUser = User(
      id: 1,
      username: 'alice',
      email: 'alice@example.com',
      displayName: 'Alice Wonderland',
      bio: 'Testing profile rendering',
      createdAt: DateTime.now(),
    );

    await tester.pumpWidget(
      MaterialApp(
        home: ProfileScreen(user: testUser),
      ),
    );

    // Initial pump and layout verification
    await tester.pump();

    expect(find.text('Alice Wonderland'), findsOneWidget);
    expect(find.text('@alice'), findsOneWidget);
    expect(find.text('Posts'), findsNWidgets(2));
    expect(find.text('Replies'), findsNWidgets(2));
  });
}
