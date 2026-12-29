import 'package:flutter/material.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key, required this.onShowMessage});
  final ValueChanged<String> onShowMessage;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  String _mountMode = 'winfsp';
  bool _streamMedia = true;
  bool _thumbnails = true;
  bool _autoStart = true;
  bool _proxyEnabled = false;

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        const Text('Режим монтирования (Windows)', style: TextStyle(fontWeight: FontWeight.w600)),
        const SizedBox(height: 8),
        SegmentedButton<String>(
          segments: const [
            ButtonSegment(value: 'winfsp', label: Text('WinFsp')),
            ButtonSegment(value: 'webdav', label: Text('WebDAV')),
          ],
          selected: {_mountMode},
          onSelectionChanged: (s) => setState(() => _mountMode = s.first),
        ),
        const SizedBox(height: 16),
        SwitchListTile(
          title: const Text('Потоковый просмотр видео'),
          subtitle: const Text('Воспроизведение без полного скачивания (HTTP Range)'),
          value: _streamMedia,
          onChanged: (v) => setState(() => _streamMedia = v),
        ),
        SwitchListTile(
          title: const Text('Миниатюры фото и видео'),
          value: _thumbnails,
          onChanged: (v) => setState(() => _thumbnails = v),
        ),
        SwitchListTile(
          title: const Text('Автозапуск и сворачивание в трей'),
          value: _autoStart,
          onChanged: (v) => setState(() => _autoStart = v),
        ),
        SwitchListTile(
          title: const Text('Общий прокси HTTP / SOCKS5'),
          value: _proxyEnabled,
          onChanged: (v) => setState(() => _proxyEnabled = v),
        ),
        const Divider(height: 28),
        OutlinedButton.icon(
          onPressed: () => widget.onShowMessage('Кэш очищен (команда отправлена в локальное ядро)'),
          icon: const Icon(Icons.cleaning_services_outlined),
          label: const Text('Очистить локальный кэш'),
        ),
      ],
    );
  }
}
