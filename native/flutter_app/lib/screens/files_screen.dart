import 'package:flutter/material.dart';
import '../models/drive_models.dart';
import '../services/core_api_client.dart';

class FilesScreen extends StatefulWidget {
  const FilesScreen({
    super.key,
    required this.api,
    required this.folders,
    required this.onShowMessage,
  });

  final CoreApiClient api;
  final List<ConnectedFolder> folders;
  final ValueChanged<String> onShowMessage;

  @override
  State<FilesScreen> createState() => _FilesScreenState();
}

class _FilesScreenState extends State<FilesScreen> {
  final TextEditingController _searchCtrl = TextEditingController();
  String _currentPath = '/';
  List<FileEntryItem> _entries = [];
  List<DuplicateGroupItem> _duplicates = [];
  bool _loading = false;
  bool _showDuplicates = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _loadPath('/');
  }

  @override
  void didUpdateWidget(covariant FilesScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.folders.length != widget.folders.length && _currentPath == '/') {
      _loadPath('/');
    }
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadPath(String path) async {
    setState(() {
      _loading = true;
      _error = null;
      _showDuplicates = false;
    });
    try {
      final list = await widget.api.listFiles(path);
      if (!mounted) return;
      setState(() {
        _currentPath = path;
        _entries = list;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  Future<void> _search(String q) async {
    final trimmed = q.trim();
    if (trimmed.isEmpty) {
      await _loadPath(_currentPath);
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
      _showDuplicates = false;
    });
    try {
      final list = await widget.api.searchAllClouds(trimmed);
      if (!mounted) return;
      setState(() {
        _entries = list;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  Future<void> _loadDuplicates() async {
    setState(() {
      _loading = true;
      _error = null;
      _showDuplicates = true;
    });
    try {
      final groups = await widget.api.findDuplicates();
      if (!mounted) return;
      setState(() {
        _duplicates = groups;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  void _goUp() {
    if (_currentPath == '/') return;
    final parts = _currentPath.split('/').where((s) => s.isNotEmpty).toList();
    if (parts.isEmpty) {
      _loadPath('/');
      return;
    }
    parts.removeLast();
    _loadPath(parts.isEmpty ? '/' : '/${parts.join('/')}');
  }

  String _joinVirtual(String name) {
    if (_currentPath == '/') return '/$name';
    return '$_currentPath/$name';
  }

  Future<void> _createFolderDialog() async {
    if (_currentPath == '/') {
      widget.onShowMessage('Корень диска только для чтения — сначала откройте папку нужного облака');
      return;
    }
    final ctrl = TextEditingController();
    final name = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Создать папку'),
        content: TextField(
          controller: ctrl,
          autofocus: true,
          decoration: const InputDecoration(
            labelText: 'Название папки',
            border: OutlineInputBorder(),
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Отмена')),
          FilledButton(onPressed: () => Navigator.pop(ctx, ctrl.text.trim()), child: const Text('Создать')),
        ],
      ),
    );
    ctrl.dispose();
    if (name == null || name.isEmpty) return;
    try {
      await widget.api.mkdir(_joinVirtual(name));
      widget.onShowMessage('Папка «$name» создана');
      await _loadPath(_currentPath);
    } catch (e) {
      widget.onShowMessage('Ошибка: $e');
    }
  }

  Future<void> _uploadDialog() async {
    if (_currentPath == '/') {
      widget.onShowMessage('Корень диска только для чтения — сначала откройте папку нужного облака');
      return;
    }
    final localCtrl = TextEditingController();
    final remoteCtrl = TextEditingController();
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Загрузить файл в облако'),
        content: SizedBox(
          width: 460,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: localCtrl,
                decoration: const InputDecoration(
                  labelText: 'Путь к файлу на компьютере (например C:\\Users\\file.pdf)',
                  border: OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: remoteCtrl,
                decoration: const InputDecoration(
                  labelText: 'Имя файла в облаке (если пусто — возьмётся исходное)',
                  border: OutlineInputBorder(),
                ),
              ),
            ],
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Отмена')),
          FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Загрузить')),
        ],
      ),
    );
    final localPath = localCtrl.text.trim().replaceAll('"', '');
    var remoteName = remoteCtrl.text.trim();
    localCtrl.dispose();
    remoteCtrl.dispose();
    if (ok != true || localPath.isEmpty) return;
    if (remoteName.isEmpty) {
      final norm = localPath.replaceAll('\\', '/');
      remoteName = norm.split('/').last;
    }
    try {
      await widget.api.uploadLocalFile(localFile: localPath, remotePath: _joinVirtual(remoteName));
      widget.onShowMessage('Файл «$remoteName» загружен и проверен по SHA-256');
      await _loadPath(_currentPath);
    } catch (e) {
      widget.onShowMessage('Ошибка загрузки: $e');
    }
  }

  Future<void> _deleteEntry(FileEntryItem e) async {
    try {
      await widget.api.deleteFile(_joinVirtual(e.name));
      widget.onShowMessage('Удалено: ${e.name}');
      await _loadPath(_currentPath);
    } catch (err) {
      widget.onShowMessage('Ошибка удаления: $err');
    }
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
          child: Row(
            children: [
              if (_currentPath != '/' && !_showDuplicates)
                IconButton(
                  onPressed: _goUp,
                  icon: const Icon(Icons.arrow_back),
                  tooltip: 'Назад',
                ),
              Expanded(
                child: TextField(
                  controller: _searchCtrl,
                  onSubmitted: _search,
                  decoration: InputDecoration(
                    hintText: 'Поиск по всем облакам (Enter)…',
                    prefixIcon: const Icon(Icons.search),
                    suffixIcon: _searchCtrl.text.isNotEmpty
                        ? IconButton(
                            icon: const Icon(Icons.close),
                            onPressed: () {
                              _searchCtrl.clear();
                              _loadPath(_currentPath);
                            },
                          )
                        : null,
                    isDense: true,
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(14)),
                  ),
                ),
              ),
              const SizedBox(width: 8),
              OutlinedButton.icon(
                onPressed: _showDuplicates ? () => _loadPath(_currentPath) : _loadDuplicates,
                icon: Icon(_showDuplicates ? Icons.folder_outlined : Icons.content_copy_outlined, size: 18),
                label: Text(_showDuplicates ? 'Файлы' : 'Дубликаты'),
              ),
              const SizedBox(width: 8),
              OutlinedButton.icon(
                onPressed: _createFolderDialog,
                icon: const Icon(Icons.create_new_folder_outlined, size: 18),
                label: const Text('Папка'),
              ),
              const SizedBox(width: 8),
              FilledButton.tonalIcon(
                onPressed: _uploadDialog,
                icon: const Icon(Icons.upload_file_outlined, size: 18),
                label: const Text('Загрузить'),
              ),
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
          child: Row(
            children: [
              Text(
                _showDuplicates ? 'Поиск дубликатов (SHA-256)' : 'Путь: Z:$_currentPath',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const Spacer(),
              IconButton(
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: 'Обновить',
                onPressed: () => _showDuplicates ? _loadDuplicates() : _loadPath(_currentPath),
              ),
            ],
          ),
        ),
        Expanded(
          child: _loading
              ? const Center(child: CircularProgressIndicator())
              : _error != null
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(24),
                        child: Text(
                          'Не удалось загрузить список:\n$_error',
                          textAlign: TextAlign.center,
                          style: TextStyle(color: scheme.error),
                        ),
                      ),
                    )
                  : _showDuplicates
                      ? _buildDuplicatesList()
                      : _buildEntriesList(),
        ),
      ],
    );
  }

  Widget _buildEntriesList() {
    if (_entries.isEmpty) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Text(
            widget.folders.isEmpty
                ? 'Подключённых облаков пока нет. Перейдите в раздел «Диски» и нажмите «Добавить диск».'
                : 'Папка пуста.',
            textAlign: TextAlign.center,
          ),
        ),
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.all(16),
      itemCount: _entries.length,
      separatorBuilder: (_, __) => const SizedBox(height: 8),
      itemBuilder: (context, i) {
        final e = _entries[i];
        return ListTile(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
          tileColor: Theme.of(context).colorScheme.surface,
          leading: Icon(e.isDir ? Icons.folder_rounded : Icons.insert_drive_file_outlined),
          title: Text(e.name),
          subtitle: Text(
            e.isDir
                ? (e.accountName.isNotEmpty ? e.accountName : 'Папка')
                : '${formatBytes(e.size)}${e.accountName.isNotEmpty ? ' · ${e.accountName}' : ''}',
          ),
          trailing: _currentPath == '/'
              ? const Icon(Icons.chevron_right)
              : IconButton(
                  icon: const Icon(Icons.delete_outline),
                  tooltip: 'Удалить',
                  onPressed: () => _deleteEntry(e),
                ),
          onTap: e.isDir ? () => _loadPath(_joinVirtual(e.name)) : null,
        );
      },
    );
  }

  Widget _buildDuplicatesList() {
    if (_duplicates.isEmpty) {
      return const Center(
        child: Text('Дубликатов по контрольной сумме SHA-256 не найдено.'),
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.all(16),
      itemCount: _duplicates.length,
      separatorBuilder: (_, __) => const SizedBox(height: 10),
      itemBuilder: (context, i) {
        final g = _duplicates[i];
        return Card(
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${g.entries.length} копии · ${formatBytes(g.sizeBytes)}',
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
                const SizedBox(height: 6),
                for (final e in g.entries)
                  Text('• ${e.accountName}: ${e.path}', style: Theme.of(context).textTheme.bodySmall),
              ],
            ),
          ),
        );
      },
    );
  }
}
