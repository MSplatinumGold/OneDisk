enum CloudService {
  yandex('Яндекс.Диск'),
  mailru('Облако Mail.ru'),
  sber('СберДиск'),
  google('Google Диск'),
  onedrive('OneDrive'),
  dropbox('Dropbox'),
  s3('S3 Хранилище'),
  webdav('WebDAV / Nextcloud');

  const CloudService(this.label);
  final String label;
}

enum AccountState { online, expired, offline, disabled }

class ConnectedFolder {
  ConnectedFolder({
    required this.id,
    required this.service,
    required this.folderName,
    required this.groupName,
    required this.driveLetter,
    required this.usedGb,
    required this.totalGb,
    required this.state,
    this.readOnly = false,
    this.hidden = false,
  });

  final String id;
  final CloudService service;
  String folderName;
  String groupName;
  String driveLetter;
  final double usedGb;
  final double totalGb;
  AccountState state;
  bool readOnly;
  bool hidden;
}
