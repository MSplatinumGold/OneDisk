import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../models/drive_models.dart';

/// Локальный клиент для связи Flutter-интерфейса (Windows и Android) с Go-ядром.
/// Все запросы идут строго на 127.0.0.1:41920 — никаких внешних серверов и телеметрии.
class CoreApiClient {
  CoreApiClient({this.baseUrl = 'http://127.0.0.1:41920'});

  final String baseUrl;
  Process? _spawnedCore;

  /// На Windows автоматически запускает onedisk-core.exe рядом с onedisk_app.exe,
  /// если локальное ядро ещё не запущено.
  Future<bool> ensureCoreRunning() async {
    if (await _isAlive()) return true;
    if (Platform.isWindows) {
      final exeDir = File(Platform.resolvedExecutable).parent.path;
      final coreExe = File('$exeDir${Platform.pathSeparator}onedisk-core.exe');
      if (coreExe.existsSync()) {
        try {
          _spawnedCore ??= await Process.start(
            coreExe.path,
            const [],
            workingDirectory: exeDir,
            mode: ProcessStartMode.detached,
          );
        } catch (_) {
          // Если запуск не удался, вернём false — интерфейс покажет кнопку повтора.
        }
      }
    }
    for (var i = 0; i < 16; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 250));
      if (await _isAlive()) return true;
    }
    return false;
  }

  Future<bool> _isAlive() async {
    try {
      await health();
      return true;
    } catch (_) {
      return false;
    }
  }

  Future<Map<String, dynamic>> health() => _getJson('/api/health');

  Future<Map<String, dynamic>> getConfig() => _getJson('/api/config');

  Future<Map<String, dynamic>> updateConfig(Map<String, dynamic> patch) async {
    final res = await _request('POST', '/api/config', body: patch);
    final decoded = jsonDecode(res);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }

  Future<List<ConnectedFolder>> listAccounts() async {
    final res = await _request('GET', '/api/accounts');
    final decoded = jsonDecode(res);
    if (decoded is! List) return <ConnectedFolder>[];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(ConnectedFolder.fromStatusJson)
        .toList();
  }

  Future<void> addAccount({
    required CloudService service,
    required String folderName,
    String groupPath = '',
    String endpoint = '',
    String username = '',
    String password = '',
    bool readOnly = false,
  }) async {
    await _request(
      'POST',
      '/api/accounts',
      body: {
        'service': service.id,
        'folder_name': folderName,
        'group_path': groupPath,
        'drive_id': 'drv-z',
        'endpoint': endpoint,
        'username': username,
        'password': password,
        'read_only': readOnly,
      },
    );
  }

  Future<void> updateAccount({
    required String accountId,
    String? folderName,
    String? groupPath,
    String? endpoint,
    String? username,
    String? password,
    bool? enabled,
    bool? hidden,
    bool? readOnly,
    String? deletePolicy,
    String? conflictPolicy,
  }) async {
    final body = <String, dynamic>{'account_id': accountId};
    if (folderName != null) body['folder_name'] = folderName;
    if (groupPath != null) body['group_path'] = groupPath;
    if (endpoint != null) body['endpoint'] = endpoint;
    if (username != null) body['username'] = username;
    if (password != null && password.isNotEmpty) body['password'] = password;
    if (enabled != null) body['enabled'] = enabled;
    if (hidden != null) body['hidden'] = hidden;
    if (readOnly != null) body['read_only'] = readOnly;
    if (deletePolicy != null) body['delete_policy'] = deletePolicy;
    if (conflictPolicy != null) body['conflict_policy'] = conflictPolicy;
    await _request('POST', '/api/accounts/update', body: body);
  }

  Future<void> deleteAccount(String accountId) async {
    await _request(
      'POST',
      '/api/accounts/delete',
      body: {'account_id': accountId},
    );
  }

  Future<List<FileEntryItem>> listFiles(String virtualPath) async {
    final encoded = Uri.encodeQueryComponent(virtualPath);
    final res = await _request('GET', '/api/files?path=$encoded');
    final decoded = jsonDecode(res);
    if (decoded is! List) return <FileEntryItem>[];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(FileEntryItem.fromJson)
        .toList();
  }

  Future<void> mkdir(String virtualPath) async {
    await _request('POST', '/api/files/mkdir', body: {'path': virtualPath});
  }

  Future<void> deleteFile(String virtualPath) async {
    await _request('POST', '/api/files/delete', body: {'path': virtualPath});
  }

  Future<void> uploadLocalFile({
    required String localFile,
    required String remotePath,
  }) async {
    await _request(
      'POST',
      '/api/files/upload',
      body: {'local_file': localFile, 'remote_path': remotePath},
    );
  }

  Future<List<FileEntryItem>> searchAllClouds(String query) async {
    final encoded = Uri.encodeQueryComponent(query);
    final data = await _getJson('/api/search?q=$encoded');
    final results = (data['results'] as List<dynamic>?) ?? const [];
    return results
        .whereType<Map<String, dynamic>>()
        .map(FileEntryItem.fromJson)
        .toList();
  }

  Future<List<DuplicateGroupItem>> findDuplicates() async {
    final data = await _getJson('/api/duplicates');
    final groups = (data['groups'] as List<dynamic>?) ?? const [];
    return groups
        .whereType<Map<String, dynamic>>()
        .map(DuplicateGroupItem.fromJson)
        .toList();
  }

  Future<List<RecoveryTaskItem>> listRecoveryTasks() async {
    final res = await _request('GET', '/api/recovery');
    final decoded = jsonDecode(res);
    if (decoded is! List) return <RecoveryTaskItem>[];
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(RecoveryTaskItem.fromJson)
        .toList();
  }

  Future<void> dismissRecovery([String taskId = '']) async {
    await _request('POST', '/api/recovery/dismiss', body: {'task_id': taskId});
  }

  Future<Map<String, dynamic>> mountStatus(String letter) async {
    final encoded = Uri.encodeQueryComponent(letter);
    return _getJson('/api/mount/status?letter=$encoded');
  }

  Future<Map<String, dynamic>> toggleMount({
    required String letter,
    required bool mount,
  }) async {
    final res = await _request(
      'POST',
      '/api/mount/toggle',
      body: {'letter': letter, 'mount': mount},
    );
    final decoded = jsonDecode(res);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }

  Future<void> openInExplorer(String letter) async {
    await _request('POST', '/api/mount/open', body: {'letter': letter});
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
        String msg = text;
        try {
          final parsed = jsonDecode(text);
          if (parsed is Map && parsed['error'] != null) {
            msg = parsed['error'].toString();
          }
        } catch (_) {}
        throw HttpException(msg, uri: uri);
      }
      return text;
    } finally {
      client.close(force: true);
    }
  }
}
