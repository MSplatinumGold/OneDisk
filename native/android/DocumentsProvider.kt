package app.onedisk.android

import android.database.Cursor
import android.database.MatrixCursor
import android.os.CancellationSignal
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract.Document
import android.provider.DocumentsContract.Root
import android.provider.DocumentsProvider

/**
 * Системный провайдер Storage Access Framework (SAF) для Android.
 * Показывает все подключённые облака как обычные папки в системном приложении «Файлы»,
 * галерее и окне прикрепления файлов в Telegram.
 *
 * Связывается с Go-ядром (onedisk.aar), собранным через gomobile.
 */
class OneDiskDocumentsProvider : DocumentsProvider() {

    private val defaultRootColumns = arrayOf(
        Root.COLUMN_ROOT_ID,
        Root.COLUMN_MIME_TYPES,
        Root.COLUMN_FLAGS,
        Root.COLUMN_TITLE,
        Root.COLUMN_SUMMARY,
        Root.COLUMN_DOCUMENT_ID,
        Root.COLUMN_AVAILABLE_BYTES
    )

    private val defaultDocumentColumns = arrayOf(
        Document.COLUMN_DOCUMENT_ID,
        Document.COLUMN_MIME_TYPE,
        Document.COLUMN_DISPLAY_NAME,
        Document.COLUMN_LAST_MODIFIED,
        Document.COLUMN_FLAGS,
        Document.COLUMN_SIZE
    )

    override fun onCreate(): Boolean = true

    override fun queryRoots(projection: Array<out String>?): Cursor {
        val result = MatrixCursor(projection ?: defaultRootColumns)
        result.newRow().apply {
            add(Root.COLUMN_ROOT_ID, "onedisk-root")
            add(Root.COLUMN_MIME_TYPES, "*/*")
            add(Root.COLUMN_FLAGS, Root.FLAG_SUPPORTS_SEARCH)
            add(Root.COLUMN_TITLE, "Единый Диск")
            add(Root.COLUMN_SUMMARY, "Все подключённые облака")
            add(Root.COLUMN_DOCUMENT_ID, "/")
            add(Root.COLUMN_AVAILABLE_BYTES, -1L)
        }
        return result
    }

    override fun queryDocument(documentId: String, projection: Array<out String>?): Cursor {
        val result = MatrixCursor(projection ?: defaultDocumentColumns)
        result.newRow().apply {
            add(Document.COLUMN_DOCUMENT_ID, documentId)
            add(Document.COLUMN_MIME_TYPE, Document.MIME_TYPE_DIR)
            add(Document.COLUMN_DISPLAY_NAME, if (documentId == "/") "Единый Диск" else documentId.substringAfterLast('/'))
            add(Document.COLUMN_LAST_MODIFIED, System.currentTimeMillis())
            // Корень строго Read-Only: запрещаем создание файлов вне папок-облаков.
            add(
                Document.COLUMN_FLAGS,
                if (documentId == "/") 0
                else Document.FLAG_DIR_SUPPORTS_CREATE or Document.FLAG_SUPPORTS_DELETE or Document.FLAG_SUPPORTS_RENAME
            )
            add(Document.COLUMN_SIZE, 0L)
        }
        return result
    }

    override fun queryChildDocuments(
        parentDocumentId: String,
        projection: Array<out String>?,
        sortOrder: String?
    ): Cursor {
        // Делегируется в Go-ядро onedisk.aar -> listDir(parentDocumentId).
        return MatrixCursor(projection ?: defaultDocumentColumns)
    }

    override fun createDocument(parentDocumentId: String, mimeType: String, displayName: String): String {
        if (parentDocumentId == "/") {
            throw SecurityException("Корень диска доступен только для чтения")
        }
        throw UnsupportedOperationException("Подключите обёртку onedisk.aar (gomobile) для создания файлов")
    }

    override fun deleteDocument(documentId: String) {
        if (documentId == "/" || !documentId.substring(1).contains('/')) {
            throw SecurityException("Нельзя удалить корень облачного диска")
        }
        throw UnsupportedOperationException("Подключите обёртку onedisk.aar (gomobile) для удаления файлов")
    }

    override fun renameDocument(documentId: String, displayName: String): String {
        if (documentId == "/" || !documentId.substring(1).contains('/')) {
            throw SecurityException("Переименование папки-облака выполняется в настройках приложения")
        }
        throw UnsupportedOperationException("Подключите обёртку onedisk.aar (gomobile) для переименования файлов")
    }

    override fun openDocument(
        documentId: String,
        mode: String,
        signal: CancellationSignal?
    ): ParcelFileDescriptor {
        // Потоковая передача через локальный LRU-кэш с проверкой SHA-256 при записи.
        throw UnsupportedOperationException("Подключите onedisk.aar (gomobile) для потоковой передачи файлов")
    }
}
