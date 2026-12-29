enum ServiceRegion { ru, global, custom }

enum CloudService {
  yandex(
    id: 'yandex',
    label: 'Яндекс.Диск',
    region: ServiceRegion.ru,
    supportsWebDavNow: true,
    defaultEndpoint: 'https://webdav.yandex.ru',
    freeTier: '5 ГБ бесплатно',
    setupHint: 'Создайте пароль приложения: Яндекс ID → Безопасность → Пароли приложений → Файлы (WebDAV). Логин — без @yandex.ru или полный email.',
  ),
  mailru(
    id: 'mailru',
    label: 'Облако Mail.ru',
    region: ServiceRegion.ru,
    supportsWebDavNow: true,
    defaultEndpoint: 'https://webdav.cloud.mail.ru',
    freeTier: '8 ГБ бесплатно',
    setupHint: 'Создайте пароль для внешнего приложения: Настройки Mail ID → Безопасность → Пароли для внешних приложений (WebDAV). Логин — полный email.',
  ),
  sber(
    id: 'sber',
    label: 'СберДиск',
    region: ServiceRegion.ru,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: '15 ГБ бесплатно',
    setupHint: 'Бета-адаптер через сессию Сбер ID. Подключение будет доступно после интеграции браузерного входа.',
  ),
  mts(
    id: 'mts',
    label: 'МТС Вторая память',
    region: ServiceRegion.ru,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: 'до 5 ГБ бесплатно',
    setupHint: 'Официального WebDAV нет — требуется модуль rclone/браузерная авторизация.',
  ),
  koofr(
    id: 'koofr',
    label: 'Koofr',
    region: ServiceRegion.global,
    supportsWebDavNow: true,
    defaultEndpoint: 'https://app.koofr.net/dav/Koofr',
    freeTier: '10 ГБ бесплатно',
    setupHint: 'В настройках Koofr создайте Password → App password и введите ваш email + созданный пароль.',
  ),
  pcloud(
    id: 'pcloud',
    label: 'pCloud',
    region: ServiceRegion.global,
    supportsWebDavNow: true,
    defaultEndpoint: 'https://webdav.pcloud.com',
    freeTier: 'до 10 ГБ бесплатно',
    setupHint: 'Для Европы укажите https://ewebdav.pcloud.com. Работает с обычным логином и паролем (если отключена 2FA).',
  ),
  box(
    id: 'box',
    label: 'Box',
    region: ServiceRegion.global,
    supportsWebDavNow: true,
    defaultEndpoint: 'https://dav.box.com/dav',
    freeTier: '10 ГБ бесплатно',
    setupHint: 'В настройках безопасности Box включите внешний пароль приложения и укажите email + пароль.',
  ),
  google(
    id: 'google',
    label: 'Google Диск',
    region: ServiceRegion.global,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: '15 ГБ бесплатно',
    setupHint: 'Требуется OAuth-модуль rclone (будет добавлен отдельным обновлением).',
  ),
  onedrive(
    id: 'onedrive',
    label: 'OneDrive',
    region: ServiceRegion.global,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: '5 ГБ бесплатно',
    setupHint: 'Требуется OAuth-модуль rclone.',
  ),
  dropbox(
    id: 'dropbox',
    label: 'Dropbox',
    region: ServiceRegion.global,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: '2 ГБ бесплатно',
    setupHint: 'Требуется OAuth-модуль rclone.',
  ),
  mega(
    id: 'mega',
    label: 'MEGA',
    region: ServiceRegion.global,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: '20 ГБ бесплатно',
    setupHint: 'Требуется модуль rclone с поддержкой шифрования MEGA.',
  ),
  terabox(
    id: 'terabox',
    label: 'TeraBox',
    region: ServiceRegion.global,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: 'до 1 ТБ бесплатно',
    setupHint: 'Требуется отдельный адаптер / rclone.',
  ),
  nextcloud(
    id: 'nextcloud',
    label: 'Nextcloud / ownCloud',
    region: ServiceRegion.custom,
    supportsWebDavNow: true,
    defaultEndpoint: '',
    freeTier: 'Свой сервер',
    setupHint: 'Укажите URL вида https://ваш-сервер/remote.php/dav/files/ЛОГИН/ и пароль приложения.',
  ),
  webdav(
    id: 'webdav',
    label: 'WebDAV-сервер',
    region: ServiceRegion.custom,
    supportsWebDavNow: true,
    defaultEndpoint: '',
    freeTier: 'Любой WebDAV',
    setupHint: 'Укажите полный https:// или http:// адрес WebDAV-папки, логин и пароль.',
  ),
  s3(
    id: 's3',
    label: 'S3-хранилище',
    region: ServiceRegion.custom,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: 'Ключ доступа',
    setupHint: 'Требуется модуль rclone S3.',
  ),
  ftp(
    id: 'ftp',
    label: 'FTP / SFTP',
    region: ServiceRegion.custom,
    supportsWebDavNow: false,
    defaultEndpoint: '',
    freeTier: 'Свой сервер',
    setupHint: 'Требуется модуль rclone FTP/SFTP.',
  );

  const CloudService({
    required this.id,
    required this.label,
    required this.region,
    required this.supportsWebDavNow,
    required this.defaultEndpoint,
    required this.freeTier,
    required this.setupHint,
  });

  final String id;
  final String label;
  final ServiceRegion region;
  final bool supportsWebDavNow;
  final String defaultEndpoint;
  final String freeTier;
  final String setupHint;

  static CloudService fromId(String? raw) {
    for (final s in CloudService.values) {
      if (s.id == raw) return s;
    }
    return CloudService.webdav;
  }
}

enum AccountState {
  online,
  expired,
  offline,
  disabled;

  static AccountState fromRaw(String? raw) {
    switch (raw) {
      case 'online':
        return AccountState.online;
      case 'expired':
        return AccountState.expired;
      case 'disabled':
        return AccountState.disabled;
      default:
        return AccountState.offline;
    }
  }
}

class ConnectedFolder {
  ConnectedFolder({
    required this.id,
    required this.service,
    required this.folderName,
    required this.groupName,
    required this.driveId,
    required this.endpoint,
    required this.username,
    required this.usedBytes,
    required this.totalBytes,
    required this.state,
    required this.error,
    required this.enabled,
    required this.hidden,
    required this.readOnly,
    required this.deletePolicy,
    required this.conflictPolicy,
  });

  final String id;
  final CloudService service;
  String folderName;
  String groupName;
  String driveId;
  String endpoint;
  String username;
  int usedBytes;
  int totalBytes;
  AccountState state;
  String error;
  bool enabled;
  bool hidden;
  bool readOnly;
  String deletePolicy;
  String conflictPolicy;

  factory ConnectedFolder.fromStatusJson(Map<String, dynamic> json) {
    final cfg = (json['Config'] as Map<String, dynamic>?) ?? const {};
    final quota = (json['Quota'] as Map<String, dynamic>?) ?? const {};
    return ConnectedFolder(
      id: (cfg['id'] ?? '').toString(),
      service: CloudService.fromId(cfg['service']?.toString()),
      folderName: (cfg['folder_name'] ?? '').toString(),
      groupName: (cfg['group_path'] ?? '').toString(),
      driveId: (cfg['drive_id'] ?? 'drv-z').toString(),
      endpoint: (cfg['endpoint'] ?? '').toString(),
      username: (cfg['username'] ?? cfg['login_hint'] ?? '').toString(),
      usedBytes: _asInt(quota['UsedBytes']),
      totalBytes: _asInt(quota['TotalBytes']),
      state: AccountState.fromRaw(json['State']?.toString()),
      error: (json['Error'] ?? '').toString(),
      enabled: cfg['enabled'] != false,
      hidden: cfg['hidden'] == true,
      readOnly: cfg['read_only'] == true,
      deletePolicy: (cfg['delete_policy'] ?? 'trash').toString(),
      conflictPolicy: (cfg['conflict_policy'] ?? 'ask').toString(),
    );
  }
}

class FileEntryItem {
  FileEntryItem({
    required this.name,
    required this.path,
    required this.isDir,
    required this.size,
    required this.accountName,
    required this.sha256,
  });

  final String name;
  final String path;
  final bool isDir;
  final int size;
  final String accountName;
  final String sha256;

  factory FileEntryItem.fromJson(Map<String, dynamic> json) {
    return FileEntryItem(
      name: (json['Name'] ?? '').toString(),
      path: (json['Path'] ?? '').toString(),
      isDir: json['IsDir'] == true,
      size: _asInt(json['Size']),
      accountName: (json['AccountName'] ?? '').toString(),
      sha256: (json['SHA256'] ?? '').toString(),
    );
  }
}

class RecoveryTaskItem {
  RecoveryTaskItem({
    required this.id,
    required this.remotePath,
    required this.size,
    required this.lastError,
  });

  final String id;
  final String remotePath;
  final int size;
  final String lastError;

  factory RecoveryTaskItem.fromJson(Map<String, dynamic> json) {
    return RecoveryTaskItem(
      id: (json['id'] ?? '').toString(),
      remotePath: (json['remote_path'] ?? '').toString(),
      size: _asInt(json['size']),
      lastError: (json['last_error'] ?? '').toString(),
    );
  }
}

class DuplicateGroupItem {
  DuplicateGroupItem({
    required this.sha256,
    required this.sizeBytes,
    required this.entries,
  });

  final String sha256;
  final int sizeBytes;
  final List<FileEntryItem> entries;

  factory DuplicateGroupItem.fromJson(Map<String, dynamic> json) {
    final list = (json['Entries'] as List<dynamic>?) ?? const [];
    return DuplicateGroupItem(
      sha256: (json['SHA256'] ?? '').toString(),
      sizeBytes: _asInt(json['SizeBytes']),
      entries: list
          .whereType<Map<String, dynamic>>()
          .map(FileEntryItem.fromJson)
          .toList(),
    );
  }
}

String formatBytes(int bytes) {
  if (bytes <= 0) return '0 Б';
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ'];
  double val = bytes.toDouble();
  int i = 0;
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024;
    i++;
  }
  return i == 0 ? '${val.toInt()} ${units[i]}' : '${val.toStringAsFixed(val >= 10 ? 0 : 1)} ${units[i]}';
}

int _asInt(dynamic v) {
  if (v is int) return v;
  if (v is num) return v.toInt();
  return int.tryParse(v?.toString() ?? '') ?? 0;
}
