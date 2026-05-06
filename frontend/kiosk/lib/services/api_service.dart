import 'dart:convert';
import 'package:http/http.dart' as http;

class ApiService {
  static const String baseUrl = 'http://localhost:8080';

  Future<String?> authenticate(String dni) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/auth'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'dni': dni}),
      );

      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        return data['token'];
      }
    } catch (e) {
      print('Auth Error: $e');
    }
    return null;
  }

  Future<bool> castVote(String candidateId, String token) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/vote'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'candidate_id': candidateId, 'token': token}),
      );

      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        return data['success'] ?? false;
      }
    } catch (e) {
      print('Vote Error: $e');
    }
    return false;
  }
}
