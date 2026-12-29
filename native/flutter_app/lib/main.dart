import 'package:flutter/material.dart';
import 'models/drive_models.dart';
import 'screens/files_screen.dart';
import 'screens/settings_screen.dart';
import 'screens/transfers_screen.dart';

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
            _themeMode = _themeMode == ThemeMode.dark
                ? ThemeMode.light
                : ThemeMode.dark;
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
  int _index = 0;

  final List<ConnectedFolder> _folders = [
    ConnectedFolder(
      id: 'ya-1',
      service: CloudService.yandex,
      folderName: 'Яндекс Работа',
      groupName: 'Работа',
      driveLetter: 'Z:',
      usedGb: 142,
      totalGb: 200,
      state: AccountState.online,
    ),
    ConnectedFolder(
      id: 'mail-1',
      service: CloudService.mailru,
      folderName: 'Семейные фото',
      groupName: 'Личное',
      driveLetter: 'Z:',
      usedGb: 64,
      totalGb: 100,
      state: AccountState.online,
    ),
    ConnectedFolder(
      id: 'sber-1',
      service: CloudService.sber,
      folderName: 'Сбер Документы',
      groupName: 'Личное',
      driveLetter: 'Z:',
      usedGb: 11,
      totalGb: 30,
      state: AccountState.expired,
    ),
  ];

  void _showMessage(String text) {
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> _renameFolderDialog(ConnectedFolder folder) async {
    final controller = TextEditingController(text: folder.folderName);
    final result = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Переименовать папку'),
        content: TextField(
          controller: controller,
          autofocus: true,
          decoration: const InputDecoration(labelText: 'Новое имя (поддержка кириллицы)'),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Отмена')),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, controller.text.trim()),
            child: const Text('Сохранить'),
          ),
        ],
      ),
    );
    controller.dispose();
    if (result != null && result.isNotEmpty) {
      setState(() => folder.folderName = result);
      _showMessage('Папка переименована в «$result» без перезапуска');
    }
  }

  Widget _buildDrivesTab() {
    return ListView.separated(
      padding: const EdgeInsets.all(16),
      itemCount: _folders.length,
      separatorBuilder: (_, __) => const SizedBox(height: 10),
      itemBuilder: (context, i) {
        final f = _folders[i];
        return ListTile(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
          tileColor: Theme.of(context).colorScheme.surface,
          leading: const Icon(Icons.folder_rounded),
          title: Text(f.folderName),
          subtitle: Text(
            '${f.service.label} · ${f.usedGb.toInt()} из ${f.totalGb.toInt()} ГБ · ${f.driveLetter}'
            '${f.readOnly ? ' · Только чтение' : ''}',
          ),
          trailing: Wrap(
            spacing: 4,
            children: [
              if (f.state == AccountState.expired)
                TextButton(
                  onPressed: () {
                    setState(() => f.state = AccountState.online);
                    _showMessage('Аккаунт «${f.folderName}» переподключён');
                  },
                  child: const Text('Войти'),
                ),
              IconButton(
                icon: const Icon(Icons.edit_outlined),
                tooltip: 'Переименовать',
                onPressed: () => _renameFolderDialog(f),
              ),
              IconButton(
                icon: Icon(f.readOnly ? Icons.lock : Icons.lock_open_outlined),
                tooltip: 'Только чтение',
                onPressed: () => setState(() => f.readOnly = !f.readOnly),
              ),
            ],
          ),
        );
      },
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
      FilesScreen(folders: _folders, onShowMessage: _showMessage),
      TransfersScreen(onShowMessage: _showMessage),
      SettingsScreen(onShowMessage: _showMessage),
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
