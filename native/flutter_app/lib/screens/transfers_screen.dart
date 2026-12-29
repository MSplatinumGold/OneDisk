import 'package:flutter/material.dart';
import '../models/drive_models.dart';
import '../services/core_api_client.dart';

class TransfersScreen extends StatefulWidget {
  const TransfersScreen({
    super.key,
    required this.api,
    required this.onShowMessage,
  });

  final CoreApiClient api;
  final ValueChanged<String> onShowMessage;

  @override
  State<TransfersScreen> createState() => _TransfersScreenState();
}

class _TransfersScreenState extends State<TransfersScreen> {
  List<RecoveryTaskItem> _recovery = [];
  int _speedLimitKbs = 0;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final tasks = await widget.api.listRecoveryTasks();
      final cfg = await widget.api.getConfig();
      if (!mounted) return;
      setState(() {
        _recovery = tasks;
        _speedLimitKbs = (cfg['speed_limit_kbs'] as num?)?.toInt() ?? 0;
        _loading = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() => _loading = false);
    }
  }

  Future<void> _setSpeedLimit(int kbs) async {
    setState(() => _speedLimitKbs = kbs);
    try {
      await widget.api.updateConfig({'speed_limit_kbs': kbs});
      widget.onShowMessage('Лимит скорости сохранён');
    } catch (e) {
      widget.onShowMessage('Ошибка сохранения лимита: $e');
    }
  }

  Future<void> _dismissAll() async {
    try {
      await widget.api.dismissRecovery();
      await _load();
      widget.onShowMessage('Журнал восстановления очищен');
    } catch (e) {
      widget.onShowMessage('Ошибка: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    const allowedLimits = [0, 5120, 10240, 25600];
    final currentLimit = allowedLimits.contains(_speedLimitKbs) ? _speedLimitKbs : 0;

    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (_recovery.isNotEmpty)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Найдены незавершённые загрузки после прошлого сбоя (${_recovery.length})',
                    style: const TextStyle(fontWeight: FontWeight.w600),
                  ),
                  const SizedBox(height: 6),
                  for (final t in _recovery)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Text(
                        '• ${t.remotePath} (${formatBytes(t.size)})${t.lastError.isNotEmpty ? ' — ${t.lastError}' : ''}',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
                  const SizedBox(height: 10),
                  FilledButton.tonal(
                    onPressed: _dismissAll,
                    child: const Text('Очистить список'),
                  ),
                ],
              ),
            ),
          ),
        const SizedBox(height: 8),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            const Text('Лимит скорости', style: TextStyle(fontWeight: FontWeight.w600)),
            DropdownButton<int>(
              value: currentLimit,
              items: const [
                DropdownMenuItem(value: 0, child: Text('Без лимита')),
                DropdownMenuItem(value: 5120, child: Text('5 МБ/с')),
                DropdownMenuItem(value: 10240, child: Text('10 МБ/с')),
                DropdownMenuItem(value: 25600, child: Text('25 МБ/с')),
              ],
              onChanged: (v) => _setSpeedLimit(v ?? 0),
            ),
          ],
        ),
        const Divider(height: 24),
        if (_recovery.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 32),
            child: Center(
              child: Text('Активных передач и ошибок журнала нет.'),
            ),
          ),
      ],
    );
  }
}
