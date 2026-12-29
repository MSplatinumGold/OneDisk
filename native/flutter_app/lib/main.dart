import 'package:flutter/material.dart';
import 'models/drive_models.dart';
import 'screens/account_dialogs.dart';
import 'screens/files_screen.dart';
import 'screens/settings_screen.dart';
import 'screens/transfers_screen.dart';
import 'services/core_api_client.dart';

void main() {
  runApp(const OneDiskApp());
}

class OneDiskApp extends StatefulWidget {
  const OneDiskApp({super.key});

  @override
  State<OneDiskApp> createState() => _OneDiskAppState();
}

class _OneDiskAppState extends State<OneDiskApp> {
  ThemeMode _themeMode = ThemeMode.system;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Единый Диск',
      debugShowCheckedModeBanner: false,
      themeMode: _themeMode,
      theme: ThemeData(
        useMaterial3: true,
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF1677E8),
          brightness: Brightness.light,
        ),
        scaffoldBackgroundColor: const Color(0xFFF4F6F9),
      ),
      darkTheme: ThemeData(
        useMaterial3: true,
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF3B96FF),
          brightness: Brightness.dark,
        ),
        scaffoldBackgroundColor: const Color(0xFF0F141B),
      ),
      home: MainShell(
        onToggleTheme: () {
          setState(() {
            _themeMode = _themeMode == ThemeMode.dark ? ThemeMode.light : ThemeMode.dark;
          });
        },
      ),
    );
  }
}

class MainShell extends StatefulWidget {
  const MainShell({super.key, required this.onToggleTheme});
  final VoidCallback onToggleTheme;

  @override
  State<MainShell> createState() => _MainShellState();
}

class _MainShellState extends State<MainShell> {
  final CoreApiClient _api = CoreApiClient();
  int _index = 0;
  bool _startingCore = true;
  bool _coreReady = false;
  bool _loadingAccounts = false;
  String _dataDir = '';
  String _davUrl = 'http://127.0.0.1:41920/dav';
  String _driveLetter = 'Z:';
  bool _mountedDrive = false;
  List<ConnectedFolder> _folders = [];

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    setState(() => _startingCore = true);
    final ok = await _api.ensureCoreRunning();
    if (!mounted) return;
    setState(() {
      _coreReady = ok;
      _startingCore = false;
    });
    if (ok) {
      await _refreshAll();
    }
  }

  Future<void> _refreshAll() async {
    setState(() => _loadingAccounts = true);
    try {
      final health = await _api.health();
      final accounts = await _api.listAccounts();
      final mount = await _api.mountStatus(_driveLetter);
      if (!mounted) return;
      setState(() {
        _dataDir = (health['data_dir'] ?? '').toString();
        _davUrl = (health['dav_url'] ?? _davUrl).toString();
        _folders = accounts;
        _mountedDrive = mount['mounted'] == true;
        _loadingAccounts = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _loadingAccounts = false);
      _showMessage('Ошибка связи с локальным ядром: $e');
    }
  }

  void _showMessage(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> _addAccount() async {
    final res = await showAddAccountDialog(context);
    if (res == null) return;
    try {
      await _api.addAccount(
        service: res.service,
        folderName: res.folderName,
        groupPath: res.groupPath,
        endpoint: res.endpoint,
        username: res.username,
        password: res.password,
        readOnly: res.readOnly,
      );
      await _refreshAll();
      _showMessage('Диск «${res.folderName}» добавлен');
    } catch (e) {
      _showMessage('Не удалось добавить диск: $e');
    }
  }

  Future<void> _editAccount(ConnectedFolder folder) async {
    final action = await showEditAccountDialog(context, folder);
    if (action == null) return;
    try {
      if (action.deleteAccount) {
        await _api.deleteAccount(folder.id);
        await _refreshAll();
        _showMessage('Аккаунт «${folder.folderName}» удалён');
        return;
      }
      await _api.updateAccount(
        accountId: folder.id,
        folderName: action.folderName,
        groupPath: action.groupPath,
        endpoint: action.endpoint,
        username: action.username,
        password: action.password,
        enabled: action.enabled,
        hidden: action.hidden,
        readOnly: action.readOnly,
        deletePolicy: action.deletePolicy,
        conflictPolicy: action.conflictPolicy,
      );
      await _refreshAll();
      _showMessage('Настройки сохранены');
    } catch (e) {
      _showMessage('Ошибка сохранения: $e');
    }
  }

  Future<void> _toggleMount(String letter, bool mount) async {
    try {
      final res = await _api.toggleMount(letter: letter, mount: mount);
      if (!mounted) return;
      setState(() {
        _driveLetter = (res['letter'] ?? letter).toString();
        _mountedDrive = res['mounted'] == true;
      });
      _showMessage(
        _mountedDrive
            ? 'Диск $_driveLetter подключён в Проводнике'
            : 'Диск $_driveLetter отключён',
      );
    } catch (e) {
      _showMessage(e.toString());
    }
  }

  Future<void> _openExplorer(String letter) async {
    try {
      await _api.openInExplorer(letter);
    } catch (e) {
      _showMessage('Не удалось открыть Проводник: $e');
    }
  }

  String _stateLabel(AccountState st) {
    switch (st) {
      case AccountState.online:
        return 'В сети';
      case AccountState.expired:
        return 'Нужен вход';
      case AccountState.disabled:
        return 'Отключён';
      case AccountState.offline:
        return 'Нет доступа';
    }
  }

  Widget _buildDrivesTab() {
    if (_startingCore) {
      return const Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            CircularProgressIndicator(),
            SizedBox(height: 12),
            Text('Запуск локального ядра onedisk-core…'),
          ],
        ),
      );
    }
    if (!_coreReady) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.error_outline, size: 42),
              const SizedBox(height: 10),
              const Text(
                'Не удалось запустить локальное ядро onedisk-core.exe.\nУбедитесь, что оно лежит в той же папке, что и onedisk_app.exe.',
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 14),
              FilledButton.icon(
                onPressed: _bootstrap,
                icon: const Icon(Icons.refresh),
                label: const Text('Повторить запуск'),
              ),
            ],
          ),
        ),
      );
    }

    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Wrap(
              spacing: 10,
              runSpacing: 10,
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(_mountedDrive ? Icons.check_circle_outline : Icons.storage_outlined),
                    const SizedBox(width: 8),
                    DropdownButton<String>(
                      value: _driveLetter,
                      underline: const SizedBox.shrink(),
                      items: const [
                        DropdownMenuItem(value: 'Z:', child: Text('Диск Z:')),
                        DropdownMenuItem(value: 'W:', child: Text('Диск W:')),
                        DropdownMenuItem(value: 'X:', child: Text('Диск X:')),
                        DropdownMenuItem(value: 'Y:', child: Text('Диск Y:')),
                      ],
                      onChanged: (v) async {
                        if (v == null) return;
                        setState(() => _driveLetter = v);
                        await _refreshAll();
                      },
                    ),
                    const SizedBox(width: 8),
                    Text(_mountedDrive ? 'Подключён в Windows' : 'Не подключён'),
                  ],
                ),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    FilledButton.tonalIcon(
                      onPressed: () => _toggleMount(_driveLetter, !_mountedDrive),
                      icon: Icon(_mountedDrive ? Icons.eject : Icons.add_to_drive),
                      label: Text(_mountedDrive ? 'Отключить $_driveLetter' : 'Подключить $_driveLetter'),
                    ),
                    if (_mountedDrive)
                      OutlinedButton.icon(
                        onPressed: () => _openExplorer(_driveLetter),
                        icon: const Icon(Icons.folder_open),
                        label: const Text('Открыть'),
                      ),
                    FilledButton.icon(
                      onPressed: _addAccount,
                      icon: const Icon(Icons.add),
                      label: const Text('Добавить диск'),
                    ),
                    IconButton(
                      onPressed: _refreshAll,
                      tooltip: 'Обновить статусы',
                      icon: const Icon(Icons.refresh),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 14),
        if (_loadingAccounts && _folders.isEmpty)
          const Padding(
            padding: EdgeInsets.all(32),
            child: Center(child: CircularProgressIndicator()),
          )
        else if (_folders.isEmpty)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(28),
              child: Column(
                children: [
                  const Icon(Icons.cloud_queue_outlined, size: 48),
                  const SizedBox(height: 10),
                  const Text(
                    'У вас пока нет подключённых облачных дисков',
                    style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 6),
                  const Text(
                    'Нажмите «Добавить диск», чтобы подключить реальный Яндекс.Диск, Облако Mail.ru, Koofr, pCloud, Box или свой WebDAV/Nextcloud.',
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 16),
                  FilledButton.icon(
                    onPressed: _addAccount,
                    icon: const Icon(Icons.add),
                    label: const Text('Добавить первый диск'),
                  ),
                ],
              ),
            ),
          )
        else
          for (final f in _folders)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                tileColor: Theme.of(context).colorScheme.surface,
                leading: const Icon(Icons.folder_rounded),
                title: Text(f.folderName),
                subtitle: Text(
                  [
                    f.service.label,
                    if (f.groupName.isNotEmpty) f.groupName,
                    _stateLabel(f.state),
                    if (f.totalBytes > 0) '${formatBytes(f.usedBytes)} из ${formatBytes(f.totalBytes)}',
                    if (f.readOnly) 'Только чтение',
                    if (f.hidden) 'Скрыт',
                    if (f.error.isNotEmpty && f.state != AccountState.online) f.error,
                  ].join(' · '),
                ),
                trailing: Wrap(
                  spacing: 4,
                  children: [
                    IconButton(
                      icon: Icon(f.readOnly ? Icons.lock : Icons.lock_open_outlined),
                      tooltip: 'Только чтение',
                      onPressed: () async {
                        try {
                          await _api.updateAccount(accountId: f.id, readOnly: !f.readOnly);
                          await _refreshAll();
                        } catch (e) {
                          _showMessage('Ошибка: $e');
                        }
                      },
                    ),
                    IconButton(
                      icon: const Icon(Icons.tune),
                      tooltip: 'Настроить аккаунт',
                      onPressed: () => _editAccount(f),
                    ),
                  ],
                ),
              ),
            ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.sizeOf(context).width >= 840;
    const destinations = [
      (Icons.cloud_outlined, Icons.cloud, 'Диски'),
      (Icons.folder_outlined, Icons.folder, 'Файлы'),
      (Icons.swap_vert_outlined, Icons.swap_vert, 'Передачи'),
      (Icons.settings_outlined, Icons.settings, 'Настройки'),
    ];

    final pages = [
      _buildDrivesTab(),
      FilesScreen(api: _api, folders: _folders, onShowMessage: _showMessage),
      TransfersScreen(api: _api, onShowMessage: _showMessage),
      SettingsScreen(
        api: _api,
        dataDir: _dataDir,
        davUrl: _davUrl,
        driveLetter: _driveLetter,
        mountedDrive: _mountedDrive,
        onToggleMount: _toggleMount,
        onOpenExplorer: _openExplorer,
        onShowMessage: _showMessage,
      ),
    ];

    final body = pages[_index];

    if (isWide) {
      return Scaffold(
        body: Row(
          children: [
            NavigationRail(
              selectedIndex: _index,
              extended: true,
              onDestinationSelected: (i) => setState(() => _index = i),
              destinations: [
                for (final d in destinations)
                  NavigationRailDestination(
                    icon: Icon(d.$1),
                    selectedIcon: Icon(d.$2),
                    label: Text(d.$3),
                  ),
              ],
            ),
            const VerticalDivider(width: 1),
            Expanded(
              child: Scaffold(
                appBar: AppBar(
                  title: const Text('Единый Диск'),
                  actions: [
                    IconButton(
                      onPressed: widget.onToggleTheme,
                      icon: const Icon(Icons.brightness_6_outlined),
                      tooltip: 'Сменить тему',
                    ),
                  ],
                ),
                body: body,
              ),
            ),
          ],
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text('Единый Диск'),
        actions: [
          IconButton(
            onPressed: widget.onToggleTheme,
            icon: const Icon(Icons.brightness_6_outlined),
          ),
        ],
      ),
      body: body,
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (i) => setState(() => _index = i),
        destinations: [
          for (final d in destinations)
            NavigationDestination(icon: Icon(d.$1), selectedIcon: Icon(d.$2), label: d.$3),
        ],
      ),
    );
  }
}
