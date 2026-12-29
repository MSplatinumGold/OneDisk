import 'dart:convert';
import 'dart:io';

/// Локальный клиент для связи Flutter-интерфейса (Windows и Android) с Go-ядром.
/// Все запросы идут строго на 127.0.0.1 — никаких внешних серверов и телеметрии.
class CoreApiClient {
  CoreApiClient({this.baseUrl = 'http://127.0.0.1:41920'});

  final String baseUrl;

  Future<Map<String, dynamic>> health() async {
    return _getJson('/api/health');
  }

  Future<List<dynamic>> listAccounts() async {
    final res = await _request('GET', '/api/accounts');
    final decoded = jsonDecode(res);
    return decoded is List ? decoded : <dynamic>[];
  }

  Future<void> renameFolder(String accountId, String newName) async {
    await _request(
      'POST',
      '/api/accounts/rename',
      body: {'account_id': accountId, 'new_name': newName},
    );
  }

  Future<Map<String, dynamic>> searchAllClouds(String query) async {
    final encoded = Uri.encodeQueryComponent(query);
    return _getJson('/api/search?q=$encoded');
  }

  Future<void> clearCache() async {
    await _request('POST', '/api/cache/clear');
  }

  Future<Map<String, dynamic>> _getJson(String path) async {
    final body = await _request('GET', path);
    final decoded = jsonDecode(body);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }

  Future<String> _request(
    String method,
    String path, {
    Map<String, dynamic>? body,
  }) async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 5);
    try {
      final uri = Uri.parse('$baseUrl$path');
      final req = await client.openUrl(method, uri);
      req.headers.contentType = ContentType.json;
      if (body != null) {
        req.write(jsonEncode(body));
      }
      final resp = await req.close();
      final text = await resp.transform(utf8.decoder).join();
      if (resp.statusCode >= 400) {
        throw HttpException('Ошибка локального ядра (${resp.statusCode}): $text', uri: uri);
      }
      return text;
    } finally {
      client.close(force: true);
    }
  }
}
