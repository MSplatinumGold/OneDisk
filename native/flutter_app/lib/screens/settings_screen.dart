import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../services/core_api_client.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.api,
    required this.dataDir,
    required this.davUrl,
    required this.driveLetter,
    required this.mountedDrive,
    required this.onToggleMount,
    required this.onOpenExplorer,
    required this.onShowMessage,
  });

  final CoreApiClient api;
  final String dataDir;
  final String davUrl;
  final String driveLetter;
  final bool mountedDrive;
  final Future<void> Function(String letter, bool mount) onToggleMount;
  final Future<void> Function(String letter) onOpenExplorer;
  final ValueChanged<String> onShowMessage;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  String _mountMode = 'webdav';
  String _hierarchy = 'nested';
  bool _streamMedia = true;
  bool _thumbnails = true;
  bool _autoStart = true;
  bool _proxyEnabled = false;
  String _proxyProtocol = 'http';
  final _proxyAddrCtrl = TextEditingController();
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _proxyAddrCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final cfg = await widget.api.getConfig();
      final cache = (cfg['cache'] as Map<String, dynamic>?) ?? const {};
      final proxy = (cfg['global_proxy'] as Map<String, dynamic>?) ?? const {};
      if (!mounted) return;
      setState(() {
        _mountMode = (cfg['mount_mode'] ?? 'webdav').toString();
        _hierarchy = (cfg['hierarchy'] ?? 'nested').toString();
        _streamMedia = cache['stream_media'] != false;
        _thumbnails = cache['thumbnails'] != false;
        _autoStart = cfg['auto_start'] != false;
        _proxyEnabled = proxy['enabled'] == true;
        _proxyProtocol = (proxy['protocol'] ?? 'http').toString();
        _proxyAddrCtrl.text = (proxy['address'] ?? '').toString();
        _loading = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() => _loading = false);
    }
  }

  Future<void> _save(Map<String, dynamic> patch) async {
    try {
      await widget.api.updateConfig(patch);
    } catch (e) {
      widget.onShowMessage('Не удалось сохранить настройки: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Подключение как диск Windows (${widget.driveLetter})',
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
                const SizedBox(height: 6),
                Text(
                  widget.mountedDrive
                      ? 'Диск ${widget.driveLetter} подключён в Проводнике.'
                      : 'Диск ${widget.driveLetter} сейчас отключён. Нажмите «Подключить диск», чтобы он появился в «Этот компьютер».',
                ),
                const SizedBox(height: 8),
                SelectableText('Локальный адрес WebDAV: ${widget.davUrl}'),
                const SizedBox(height: 10),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    FilledButton.icon(
                      onPressed: () => widget.onToggleMount(widget.driveLetter, !widget.mountedDrive),
                      icon: Icon(widget.mountedDrive ? Icons.eject : Icons.usb),
                      label: Text(widget.mountedDrive ? 'Отключить ${widget.driveLetter}' : 'Подключить диск ${widget.driveLetter}'),
                    ),
                    if (widget.mountedDrive)
                      OutlinedButton.icon(
                        onPressed: () => widget.onOpenExplorer(widget.driveLetter),
                        icon: const Icon(Icons.folder_open),
                        label: const Text('Открыть в Проводнике'),
                      ),
                    OutlinedButton.icon(
                      onPressed: () {
                        Clipboard.setData(ClipboardData(text: widget.davUrl));
                        widget.onShowMessage('Адрес WebDAV скопирован');
                      },
                      icon: const Icon(Icons.copy),
                      label: const Text('Копировать адрес'),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 16),
        const Text('Режим монтирования (Windows)', style: TextStyle(fontWeight: FontWeight.w600)),
        const SizedBox(height: 8),
        SegmentedButton<String>(
          segments: const [
            ButtonSegment(value: 'webdav', label: Text('WebDAV (встроенный)')),
            ButtonSegment(value: 'winfsp', label: Text('WinFsp (позже)')),
          ],
          selected: {_mountMode == 'winfsp' ? 'winfsp' : 'webdav'},
          onSelectionChanged: (s) {
            setState(() => _mountMode = s.first);
            _save({'mount_mode': _mountMode});
          },
        ),
        const SizedBox(height: 16),
        const Text('Структура папок на диске', style: TextStyle(fontWeight: FontWeight.w600)),
        const SizedBox(height: 8),
        SegmentedButton<String>(
          segments: const [
            ButtonSegment(value: 'nested', label: Text('По группам')),
            ButtonSegment(value: 'flat', label: Text('Все в корне')),
          ],
          selected: {_hierarchy == 'flat' ? 'flat' : 'nested'},
          onSelectionChanged: (s) {
            setState(() => _hierarchy = s.first);
            _save({'hierarchy': _hierarchy});
          },
        ),
        const SizedBox(height: 12),
        SwitchListTile(
          title: const Text('Потоковый просмотр видео'),
          subtitle: const Text('Воспроизведение без полного скачивания (HTTP Range)'),
          value: _streamMedia,
          onChanged: (v) {
            setState(() => _streamMedia = v);
            _save({'stream_media': v});
          },
        ),
        SwitchListTile(
          title: const Text('Миниатюры фото и видео'),
          value: _thumbnails,
          onChanged: (v) {
            setState(() => _thumbnails = v);
            _save({'thumbnails': v});
          },
        ),
        SwitchListTile(
          title: const Text('Автозапуск и сворачивание в трей'),
          value: _autoStart,
          onChanged: (v) {
            setState(() => _autoStart = v);
            _save({'auto_start': v});
          },
        ),
        SwitchListTile(
          title: const Text('Общий прокси HTTP / SOCKS5'),
          value: _proxyEnabled,
          onChanged: (v) {
            setState(() => _proxyEnabled = v);
            _save({
              'global_proxy': {
                'enabled': v,
                'protocol': _proxyProtocol,
                'address': _proxyAddrCtrl.text.trim(),
              },
            });
          },
        ),
        if (_proxyEnabled)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
            child: Row(
              children: [
                DropdownButton<String>(
                  value: _proxyProtocol == 'socks5' ? 'socks5' : 'http',
                  items: const [
                    DropdownMenuItem(value: 'http', child: Text('HTTP')),
                    DropdownMenuItem(value: 'socks5', child: Text('SOCKS5')),
                  ],
                  onChanged: (v) {
                    setState(() => _proxyProtocol = v ?? 'http');
                    _save({
                      'global_proxy': {
                        'enabled': _proxyEnabled,
                        'protocol': _proxyProtocol,
                        'address': _proxyAddrCtrl.text.trim(),
                      },
                    });
                  },
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: TextField(
                    controller: _proxyAddrCtrl,
                    decoration: const InputDecoration(
                      labelText: 'Адрес прокси (host:port)',
                      border: OutlineInputBorder(),
                      isDense: true,
                    ),
                    onSubmitted: (addr) => _save({
                      'global_proxy': {
                        'enabled': _proxyEnabled,
                        'protocol': _proxyProtocol,
                        'address': addr.trim(),
                      },
                    }),
                  ),
                ),
              ],
            ),
          ),
        const Divider(height: 28),
        if (widget.dataDir.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: SelectableText(
              'Папка настроек (не удаляется при обновлении):\n${widget.dataDir}',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
        OutlinedButton.icon(
          onPressed: () async {
            try {
              await widget.api.clearCache();
              widget.onShowMessage('Локальный кэш очищен');
            } catch (e) {
              widget.onShowMessage('Ошибка очистки кэша: $e');
            }
          },
          icon: const Icon(Icons.cleaning_services_outlined),
          label: const Text('Очистить локальный кэш'),
        ),
      ],
    );
  }
}
