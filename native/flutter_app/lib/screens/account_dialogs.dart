import 'package:flutter/material.dart';
import '../models/drive_models.dart';

class AddAccountResult {
  AddAccountResult({
    required this.service,
    required this.folderName,
    required this.groupPath,
    required this.endpoint,
    required this.username,
    required this.password,
    required this.readOnly,
  });

  final CloudService service;
  final String folderName;
  final String groupPath;
  final String endpoint;
  final String username;
  final String password;
  final bool readOnly;
}

Future<AddAccountResult?> showAddAccountDialog(BuildContext context) {
  return showDialog<AddAccountResult>(
    context: context,
    builder: (_) => const _AddAccountDialog(),
  );
}

class _AddAccountDialog extends StatefulWidget {
  const _AddAccountDialog();

  @override
  State<_AddAccountDialog> createState() => _AddAccountDialogState();
}

class _AddAccountDialogState extends State<_AddAccountDialog> {
  ServiceRegion _region = ServiceRegion.ru;
  CloudService _selected = CloudService.yandex;
  final _folderCtrl = TextEditingController(text: 'Яндекс Диск');
  final _groupCtrl = TextEditingController();
  final _endpointCtrl = TextEditingController(text: CloudService.yandex.defaultEndpoint);
  final _userCtrl = TextEditingController();
  final _passCtrl = TextEditingController();
  bool _readOnly = false;
  bool _obscure = true;
  String? _error;

  @override
  void dispose() {
    _folderCtrl.dispose();
    _groupCtrl.dispose();
    _endpointCtrl.dispose();
    _userCtrl.dispose();
    _passCtrl.dispose();
    super.dispose();
  }

  void _pickService(CloudService svc) {
    setState(() {
      _selected = svc;
      _folderCtrl.text = svc.label;
      _endpointCtrl.text = svc.defaultEndpoint;
      _error = null;
    });
  }

  void _submit() {
    final folder = _folderCtrl.text.trim();
    if (folder.isEmpty) {
      setState(() => _error = 'Укажите имя папки на виртуальном диске.');
      return;
    }
    if (_selected.supportsWebDavNow && _endpointCtrl.text.trim().isEmpty) {
      setState(() => _error = 'Укажите адрес WebDAV-сервера (https://...).');
      return;
    }
    if (_selected.supportsWebDavNow && _userCtrl.text.trim().isEmpty) {
      setState(() => _error = 'Укажите логин или email.');
      return;
    }
    Navigator.pop(
      context,
      AddAccountResult(
        service: _selected,
        folderName: folder,
        groupPath: _groupCtrl.text.trim(),
        endpoint: _endpointCtrl.text.trim(),
        username: _userCtrl.text.trim(),
        password: _passCtrl.text,
        readOnly: _readOnly,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final services = CloudService.values.where((s) => s.region == _region).toList();
    final scheme = Theme.of(context).colorScheme;

    return AlertDialog(
      title: const Text('Добавить облачный диск'),
      content: SizedBox(
        width: 560,
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Wrap(
                spacing: 8,
                children: [
                  ChoiceChip(
                    label: const Text('Российские'),
                    selected: _region == ServiceRegion.ru,
                    onSelected: (_) {
                      setState(() => _region = ServiceRegion.ru);
                      _pickService(CloudService.yandex);
                    },
                  ),
                  ChoiceChip(
                    label: const Text('Зарубежные'),
                    selected: _region == ServiceRegion.global,
                    onSelected: (_) {
                      setState(() => _region = ServiceRegion.global);
                      _pickService(CloudService.koofr);
                    },
                  ),
                  ChoiceChip(
                    label: const Text('Свой сервер'),
                    selected: _region == ServiceRegion.custom,
                    onSelected: (_) {
                      setState(() => _region = ServiceRegion.custom);
                      _pickService(CloudService.nextcloud);
                    },
                  ),
                ],
              ),
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final s in services)
                    ChoiceChip(
                      label: Text('${s.label} (${s.supportsWebDavNow ? 'WebDAV готов' : 'скоро rclone'})'),
                      selected: _selected == s,
                      onSelected: (_) => _pickService(s),
                    ),
                ],
              ),
              const SizedBox(height: 12),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHighest.withAlpha(140),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Text(
                  '${_selected.freeTier} · ${_selected.setupHint}',
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ),
              const SizedBox(height: 14),
              TextField(
                controller: _folderCtrl,
                decoration: const InputDecoration(
                  labelText: 'Имя папки на диске Z: (поддержка кириллицы)',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _groupCtrl,
                decoration: const InputDecoration(
                  labelText: 'Группа (необязательно, например: Работа)',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
              ),
              if (_selected.supportsWebDavNow) ...[
                const SizedBox(height: 10),
                TextField(
                  controller: _endpointCtrl,
                  decoration: const InputDecoration(
                    labelText: 'Адрес WebDAV-сервера',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: _userCtrl,
                  decoration: const InputDecoration(
                    labelText: 'Логин / email',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: _passCtrl,
                  obscureText: _obscure,
                  decoration: InputDecoration(
                    labelText: 'Пароль приложения (хранится в зашифрованном хранилище)',
                    border: const OutlineInputBorder(),
                    isDense: true,
                    suffixIcon: IconButton(
                      icon: Icon(_obscure ? Icons.visibility_outlined : Icons.visibility_off_outlined),
                      onPressed: () => setState(() => _obscure = !_obscure),
                    ),
                  ),
                ),
              ],
              const SizedBox(height: 6),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Только чтение'),
                value: _readOnly,
                onChanged: (v) => setState(() => _readOnly = v),
              ),
              if (_error != null)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Text(_error!, style: TextStyle(color: scheme.error)),
                ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context), child: const Text('Отмена')),
        FilledButton(onPressed: _submit, child: const Text('Подключить')),
      ],
    );
  }
}

class EditAccountAction {
  EditAccountAction({
    this.deleteAccount = false,
    this.folderName,
    this.groupPath,
    this.endpoint,
    this.username,
    this.password,
    this.enabled,
    this.hidden,
    this.readOnly,
    this.deletePolicy,
    this.conflictPolicy,
  });

  final bool deleteAccount;
  final String? folderName;
  final String? groupPath;
  final String? endpoint;
  final String? username;
  final String? password;
  final bool? enabled;
  final bool? hidden;
  final bool? readOnly;
  final String? deletePolicy;
  final String? conflictPolicy;
}

Future<EditAccountAction?> showEditAccountDialog(BuildContext context, ConnectedFolder folder) {
  return showDialog<EditAccountAction>(
    context: context,
    builder: (_) => _EditAccountDialog(folder: folder),
  );
}

class _EditAccountDialog extends StatefulWidget {
  const _EditAccountDialog({required this.folder});
  final ConnectedFolder folder;

  @override
  State<_EditAccountDialog> createState() => _EditAccountDialogState();
}

class _EditAccountDialogState extends State<_EditAccountDialog> {
  late final TextEditingController _folderCtrl;
  late final TextEditingController _groupCtrl;
  late final TextEditingController _endpointCtrl;
  late final TextEditingController _userCtrl;
  final _passCtrl = TextEditingController();
  late bool _enabled;
  late bool _hidden;
  late bool _readOnly;
  late String _deletePolicy;
  late String _conflictPolicy;

  @override
  void initState() {
    super.initState();
    _folderCtrl = TextEditingController(text: widget.folder.folderName);
    _groupCtrl = TextEditingController(text: widget.folder.groupName);
    _endpointCtrl = TextEditingController(text: widget.folder.endpoint);
    _userCtrl = TextEditingController(text: widget.folder.username);
    _enabled = widget.folder.enabled;
    _hidden = widget.folder.hidden;
    _readOnly = widget.folder.readOnly;
    _deletePolicy = widget.folder.deletePolicy;
    _conflictPolicy = widget.folder.conflictPolicy;
  }

  @override
  void dispose() {
    _folderCtrl.dispose();
    _groupCtrl.dispose();
    _endpointCtrl.dispose();
    _userCtrl.dispose();
    _passCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return AlertDialog(
      title: Text('Настройки: ${widget.folder.folderName}'),
      content: SizedBox(
        width: 520,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: _folderCtrl,
                decoration: const InputDecoration(
                  labelText: 'Имя папки на диске',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _groupCtrl,
                decoration: const InputDecoration(
                  labelText: 'Группа (например: Работа)',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
              ),
              if (widget.folder.service.supportsWebDavNow) ...[
                const SizedBox(height: 10),
                TextField(
                  controller: _endpointCtrl,
                  decoration: const InputDecoration(
                    labelText: 'Адрес WebDAV',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: _userCtrl,
                  decoration: const InputDecoration(
                    labelText: 'Логин / email',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: _passCtrl,
                  obscureText: true,
                  decoration: const InputDecoration(
                    labelText: 'Новый пароль приложения (оставьте пустым, чтобы не менять)',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
              ],
              const SizedBox(height: 10),
              DropdownButtonFormField<String>(
                value: const ['ask', 'trash', 'purge'].contains(_deletePolicy) ? _deletePolicy : 'trash',
                decoration: const InputDecoration(
                  labelText: 'При удалении файлов',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
                items: const [
                  DropdownMenuItem(value: 'trash', child: Text('В корзину облака')),
                  DropdownMenuItem(value: 'ask', child: Text('Спрашивать каждый раз')),
                  DropdownMenuItem(value: 'purge', child: Text('Удалять сразу навсегда')),
                ],
                onChanged: (v) => setState(() => _deletePolicy = v ?? 'trash'),
              ),
              const SizedBox(height: 10),
              DropdownButtonFormField<String>(
                value: const ['ask', 'keep_local', 'keep_remote', 'rename_copy'].contains(_conflictPolicy)
                    ? _conflictPolicy
                    : 'ask',
                decoration: const InputDecoration(
                  labelText: 'При конфликте версий',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
                items: const [
                  DropdownMenuItem(value: 'ask', child: Text('Спрашивать пользователя')),
                  DropdownMenuItem(value: 'keep_local', child: Text('Оставлять локальную')),
                  DropdownMenuItem(value: 'keep_remote', child: Text('Оставлять облачную')),
                  DropdownMenuItem(value: 'rename_copy', child: Text('Сохранять обе копии')),
                ],
                onChanged: (v) => setState(() => _conflictPolicy = v ?? 'ask'),
              ),
              const SizedBox(height: 8),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Аккаунт включён'),
                value: _enabled,
                onChanged: (v) => setState(() => _enabled = v),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Скрыть папку на виртуальном диске'),
                value: _hidden,
                onChanged: (v) => setState(() => _hidden = v),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Только чтение'),
                value: _readOnly,
                onChanged: (v) => setState(() => _readOnly = v),
              ),
              const SizedBox(height: 4),
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  style: TextButton.styleFrom(foregroundColor: scheme.error),
                  onPressed: () => Navigator.pop(context, EditAccountAction(deleteAccount: true)),
                  icon: const Icon(Icons.delete_outline),
                  label: const Text('Отключить и удалить аккаунт'),
                ),
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context), child: const Text('Отмена')),
        FilledButton(
          onPressed: () => Navigator.pop(
            context,
            EditAccountAction(
              folderName: _folderCtrl.text.trim(),
              groupPath: _groupCtrl.text.trim(),
              endpoint: _endpointCtrl.text.trim(),
              username: _userCtrl.text.trim(),
              password: _passCtrl.text,
              enabled: _enabled,
              hidden: _hidden,
              readOnly: _readOnly,
              deletePolicy: _deletePolicy,
              conflictPolicy: _conflictPolicy,
            ),
          ),
          child: const Text('Сохранить'),
        ),
      ],
    );
  }
}
