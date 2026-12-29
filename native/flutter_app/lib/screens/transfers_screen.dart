import 'package:flutter/material.dart';

class TransferItem {
  TransferItem({
    required this.id,
    required this.fileName,
    required this.direction,
    required this.progress,
    this.paused = false,
  });

  final String id;
  final String fileName;
  final String direction;
  final double progress;
  bool paused;
}

class TransfersScreen extends StatefulWidget {
  const TransfersScreen({super.key, required this.onShowMessage});
  final ValueChanged<String> onShowMessage;

  @override
  State<TransfersScreen> createState() => _TransfersScreenState();
}

class _TransfersScreenState extends State<TransfersScreen> {
  bool _hasRecoveryTasks = true;
  int _speedLimitMbps = 0;

  final List<TransferItem> _items = [
    TransferItem(
      id: 't-1',
      fileName: 'Монтаж проекта.mp4',
      direction: 'Видео и бэкапы → ПК (кэш)',
      progress: 0.42,
    ),
    TransferItem(
      id: 't-2',
      fileName: 'Договор 2026.docx',
      direction: 'Яндекс Работа → Google Проекты',
      progress: 0.78,
    ),
  ];

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (_hasRecoveryTasks)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'Найдены недогруженные файлы после прошлого сбоя',
                    style: TextStyle(fontWeight: FontWeight.w600),
                  ),
                  const SizedBox(height: 6),
                  const Text('Программа ждёт вашего решения перед возобновлением отправки.'),
                  const SizedBox(height: 10),
                  Wrap(
                    spacing: 8,
                    children: [
                      FilledButton(
                        onPressed: () {
                          setState(() => _hasRecoveryTasks = false);
                          widget.onShowMessage('Недогруженные файлы возвращены в очередь');
                        },
                        child: const Text('Возобновить'),
                      ),
                      TextButton(
                        onPressed: () {
                          setState(() => _hasRecoveryTasks = false);
                          widget.onShowMessage('Очередь восстановления очищена');
                        },
                        child: const Text('Удалить'),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        const SizedBox(height: 12),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            const Text('Лимит скорости', style: TextStyle(fontWeight: FontWeight.w600)),
            DropdownButton<int>(
              value: _speedLimitMbps,
              items: const [
                DropdownMenuItem(value: 0, child: Text('Без лимита')),
                DropdownMenuItem(value: 5, child: Text('5 МБ/с')),
                DropdownMenuItem(value: 10, child: Text('10 МБ/с')),
                DropdownMenuItem(value: 25, child: Text('25 МБ/с')),
              ],
              onChanged: (v) => setState(() => _speedLimitMbps = v ?? 0),
            ),
          ],
        ),
        const SizedBox(height: 8),
        for (final item in _items)
          Card(
            margin: const EdgeInsets.only(bottom: 10),
            child: ListTile(
              title: Text(item.fileName),
              subtitle: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(item.direction),
                  const SizedBox(height: 6),
                  LinearProgressIndicator(value: item.progress),
                ],
              ),
              trailing: IconButton(
                icon: Icon(item.paused ? Icons.play_arrow : Icons.pause),
                onPressed: () => setState(() => item.paused = !item.paused),
              ),
            ),
          ),
      ],
    );
  }
}
