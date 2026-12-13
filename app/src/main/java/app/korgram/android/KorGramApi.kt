package app.korgram.android

import org.json.JSONArray
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

data class TelegramLoginRequest(val attemptId: String, val botUrl: String)
data class TelegramLoginResult(val sessionToken: String)
data class ChatSummary(
    val id: String,
    val type: String,
    val title: String,
    val peerAccountId: String,
    val peerDisplayName: String,
    val peerKorGramId: String,
    val lastMessage: String,
    val unreadCount: Int
) {
    val displayTitle: String
        get() = if (type == "group" && title.isNotBlank()) title
        else peerDisplayName.ifBlank { peerKorGramId.ifBlank { "Чат" } }
}
data class MessageSummary(
    val id: Long,
    val senderAccountId: String,
    val body: String,
    val createdAt: String
)

object KorGramApi {
    fun requestTelegramLogin(baseUrl: String): TelegramLoginRequest {
        val json = post(baseUrl, "/v1/auth/telegram/request", JSONObject())
        return TelegramLoginRequest(json.getString("attempt_id"), json.getString("bot_url"))
    }

    fun verifyTelegramLogin(baseUrl: String, attemptId: String, code: String): TelegramLoginResult {
        val body = JSONObject().put("attempt_id", attemptId).put("code", code)
        val json = post(baseUrl, "/v1/auth/telegram/verify", body)
        return TelegramLoginResult(json.getString("session_token"))
    }

    fun getChats(baseUrl: String, sessionToken: String): List<ChatSummary> {
        val json = get(baseUrl, "/v1/chats", sessionToken)
        val array = json.optJSONArray("chats") ?: JSONArray()
        return (0 until array.length()).mapNotNull { index ->
            val item = array.optJSONObject(index) ?: return@mapNotNull null
            ChatSummary(
                id = item.optString("id"),
                type = item.optString("type"),
                title = item.optString("title"),
                peerAccountId = item.optString("peer_account_id"),
                peerDisplayName = item.optString("peer_display_name"),
                peerKorGramId = item.optString("peer_korgram_id"),
                lastMessage = item.optString("last_message"),
                unreadCount = item.optInt("unread_count")
            )
        }
    }

    fun getMessages(baseUrl: String, sessionToken: String, chatId: String): List<MessageSummary> {
        val json = get(baseUrl, "/v1/chats/${chatId}/messages?limit=100", sessionToken)
        val array = json.optJSONArray("messages") ?: JSONArray()
        return (0 until array.length()).mapNotNull { index ->
            val item = array.optJSONObject(index) ?: return@mapNotNull null
            MessageSummary(
                id = item.optLong("id"),
                senderAccountId = item.optString("sender_account_id"),
                body = item.optString("body"),
                createdAt = item.optString("created_at")
            )
        }
    }

    private fun post(baseUrl: String, path: String, body: JSONObject): JSONObject {
        val connection = (URL(baseUrl.trimEnd('/') + path).openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            connectTimeout = 10_000
            readTimeout = 15_000
            doOutput = true
            setRequestProperty("Content-Type", "application/json")
        }
        try {
            connection.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
            return readResponse(connection)
        } finally {
            connection.disconnect()
        }
    }

    private fun get(baseUrl: String, path: String, sessionToken: String): JSONObject {
        val connection = (URL(baseUrl.trimEnd('/') + path).openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 10_000
            readTimeout = 15_000
            setRequestProperty("Authorization", "Bearer $sessionToken")
        }
        try {
            return readResponse(connection)
        } finally {
            connection.disconnect()
        }
    }

    private fun readResponse(connection: HttpURLConnection): JSONObject {
        val status = connection.responseCode
        val stream = if (status in 200..299) connection.inputStream else connection.errorStream
        val response = stream?.bufferedReader()?.use { it.readText() }.orEmpty()
        if (status !in 200..299) {
            throw IllegalStateException("Сервер KorGram вернул ошибку ($status)")
        }
        return JSONObject(response)
    }
}
