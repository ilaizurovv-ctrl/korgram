package app.korgram.android

import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

data class TelegramLoginRequest(val attemptId: String, val botUrl: String)
data class TelegramLoginResult(val sessionToken: String)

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
            val status = connection.responseCode
            val stream = if (status in 200..299) connection.inputStream else connection.errorStream
            val response = stream?.bufferedReader()?.use { it.readText() }.orEmpty()
            if (status !in 200..299) throw IllegalStateException("Сервер KorGram вернул ошибку ($status)")
            return JSONObject(response)
        } finally {
            connection.disconnect()
        }
    }
}
