import 'package:flutter/material.dart';
import '../models/drive_models.dart';

class FilesScreen extends StatefulWidget {
  const FilesScreen({
    super.key,
    required this.folders,
    required this.onShowMessage,
  });

  final List<ConnectedFolder> folders;
  final ValueChanged<String> onShowMessage;

  @override
  State<FilesScreen> createState() => _FilesScreenState();
}

class _FilesScreenState extends State<FilesScreen> {
  final TextEditingController _searchCtrl = TextEditingController();
  ConnectedFolder? _openedFolder;
  String _query = '';

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final visibleFolders = widget.folders
        .where((f) => !f.hidden && (_query.isEmpty || f.folderName.toLowerCase().contains(_query.toLowerCase())))
        .toList();

    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
          child: Row(
            children: [
              if (_openedFolder != null)
                IconButton(
                  onPressed: () => setState(() => _openedFolder = null),
                  icon: const Icon(Icons.arrow_back),
                  tooltip: 'Назад к корню диска',
                ),
              Expanded(
                child: TextField(
                  controller: _searchCtrl,
                  onChanged: (v) => setState(() => _query = v.trim()),
                  decoration: InputDecoration(
                    hintText: 'Поиск сразу по всем облакам…',
                    prefixIcon: const Icon(Icons.search),
                    isDense: true,
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(14)),
                  ),
                ),
              ),
              const SizedBox(width: 8),
              FilledButton.tonalIcon(
                onPressed: () {
                  if (_openedFolder == null) {
                    widget.onShowMessage('Корень диска только для чтения: откройте папку нужного облака');
                  } else if (_openedFolder!.readOnly) {
                    widget.onShowMessage('Эта папка открыта в режиме «Только чтение»');
                  } else {
                    widget.onShowMessage('Файл добавлен в защищённую очередь загрузки');
                  }
                },
                icon: const Icon(Icons.upload_file_outlined, size: 18),
                label: Text(_openedFolder == null ? 'В корень' : 'Загрузить'),
              ),
            ],
          ),
        ),
        Expanded(
          child: _openedFolder == null
              ? ListView.separated(
                  padding: const EdgeInsets.all(16),
                  itemCount: visibleFolders.length,
                  separatorBuilder: (_, __) => const SizedBox(height: 8),
                  itemBuilder: (context, i) {
                    final f = visibleFolders[i];
                    return ListTile(
                      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                      tileColor: Theme.of(context).colorScheme.surface,
                      leading: const Icon(Icons.folder_rounded),
                      title: Text(f.folderName),
                      subtitle: Text(
                        '${f.driveLetter}\\${f.groupName}\\${f.folderName}'
                        '${f.readOnly ? ' · Только чтение' : ''}',
                      ),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: () => setState(() => _openedFolder = f),
                    );
                  },
                )
              : Center(
                  child: Padding(
                    padding: const EdgeInsets.all(24),
                    child: Text(
                      'Открыта папка «${_openedFolder!.folderName}» (${_openedFolder!.service.label}).\n'
                      'Содержимое подгружается из Go-ядра через /api/search и WebDAV/WinFsp.',
                      textAlign: TextAlign.center,
                    ),
                  ),
                ),
        ),
      ],
    );
  }
}
