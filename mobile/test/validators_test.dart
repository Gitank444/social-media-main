import 'package:flutter_test/flutter_test.dart';
import 'package:mobile/core/validators.dart';

void main() {
  group('PasswordValidator', () {
    test('rejects empty password', () {
      expect(PasswordValidator.validate(''), isNotNull);
      expect(PasswordValidator.validate(null), isNotNull);
    });

    test('rejects short passwords', () {
      expect(PasswordValidator.validate('Ab1!'), contains('8 characters'));
    });

    test('rejects passwords without letters', () {
      expect(PasswordValidator.validate('12345678!'), contains('at least one letter'));
    });

    test('rejects passwords without digits', () {
      expect(PasswordValidator.validate('abcdefgh!'), contains('at least one number'));
    });

    test('rejects passwords without symbols', () {
      expect(PasswordValidator.validate('password123'), contains('at least one special symbol'));
    });

    test('accepts valid passwords', () {
      expect(PasswordValidator.validate('Password123!'), isNull);
      expect(PasswordValidator.validate('SecurePass99#'), isNull);
    });
  });
}
