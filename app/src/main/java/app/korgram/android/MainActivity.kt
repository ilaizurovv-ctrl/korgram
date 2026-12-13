package app.korgram.android

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Chat
import androidx.compose.material.icons.filled.People
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { KorGramApp(BuildConfig.KORGRAM_API_BASE_URL) }
    }
}

@Composable
private fun KorGramApp(apiBaseUrl: String) {
    val context = LocalContext.current
    val sessionStore = remember { SessionStore(context) }
    var sessionToken by remember { mutableStateOf(sessionStore.read()) }
    MaterialTheme(
        colorScheme = MaterialTheme.colorScheme.copy(
            primary = Color(0xFF2878D0),
            secondary = Color(0xFF55A7E8),
            background = Color(0xFFF4F7FB)
        )
    ) {
        if (sessionToken == null) {
            TelegramLoginScreen(apiBaseUrl) { token ->
                sessionStore.save(token)
                sessionToken = token
            }
        } else {
            MessengerHome(apiBaseUrl, sessionToken!!)
        }
    }
}

@Composable
private fun TelegramLoginScreen(apiBaseUrl: String, onSignedIn: (String) -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var attemptId by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var message by remember { mutableStateOf("Войдите через Telegram. Номер телефона не требуется.") }

    Column(
        Modifier.fillMaxSize().padding(28.dp),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        Text("KorGram", style = MaterialTheme.typography.headlineLarge, fontWeight = FontWeight.Bold, color = Color(0xFF173B62))
        Text("Вход в мессенджер", modifier = Modifier.padding(top = 8.dp), color = Color.Gray)
        Button(
            onClick = {
                scope.launch {
                    busy = true
                    message = "Создаём запрос на вход…"
                    try {
                        val request = withContext(Dispatchers.IO) { KorGramApi.requestTelegramLogin(apiBaseUrl) }
                        attemptId = request.attemptId
                        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(request.botUrl)))
                        message = "Откройте чат с ботом KorGram в Telegram. Он пришлёт одноразовый код."
                    } catch (error: Exception) {
                        message = error.message ?: "Не удалось связаться с сервером KorGram."
                    } finally { busy = false }
                }
            },
            enabled = !busy,
            modifier = Modifier.fillMaxWidth().padding(top = 28.dp)
        ) { Text(if (busy) "Подождите…" else "Продолжить через Telegram") }
        if (attemptId.isNotEmpty()) {
            OutlinedTextField(
                value = code,
                onValueChange = { code = it.filter(Char::isDigit).take(6) },
                label = { Text("Код из Telegram") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                modifier = Modifier.fillMaxWidth().padding(top = 16.dp)
            )
            Button(
                onClick = {
                    scope.launch {
                        busy = true
                        try {
                            val result = withContext(Dispatchers.IO) {
                                KorGramApi.verifyTelegramLogin(apiBaseUrl, attemptId, code)
                            }
                            onSignedIn(result.sessionToken)
                        } catch (error: Exception) {
                            message = error.message ?: "Код неверный или устарел. Запросите новый."
                        } finally { busy = false }
                    }
                },
                enabled = !busy && code.length == 6,
                modifier = Modifier.fillMaxWidth().padding(top = 12.dp)
            ) { Text("Подтвердить код") }
        }
        Text(message, color = Color.Gray, modifier = Modifier.padding(top = 18.dp))
    }
}

@Composable
private fun MessengerHome(apiBaseUrl: String, sessionToken: String) {
    var selectedTab by remember { mutableIntStateOf(0) }
    var selectedChat by remember { mutableStateOf<ChatSummary?>(null) }
    var chats by remember { mutableStateOf<List<ChatSummary>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var loadError by remember { mutableStateOf<String?>(null) }

    suspend fun refreshChats() {
        loading = true
        loadError = null
        try {
            chats = withContext(Dispatchers.IO) { KorGramApi.getChats(apiBaseUrl, sessionToken) }
        } catch (error: Exception) {
            loadError = error.message ?: "Не удалось загрузить чаты."
        } finally {
            loading = false
        }
    }

    LaunchedEffect(sessionToken) { refreshChats() }

    if (selectedChat != null) {
        ConversationScreen(
            apiBaseUrl = apiBaseUrl,
            sessionToken = sessionToken,
            chat = selectedChat!!,
            onBack = { selectedChat = null }
        )
        return
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        bottomBar = {
            NavigationBar {
                NavigationBarItem(selectedTab == 0, { selectedTab = 0 }, icon = { Icon(Icons.Default.Chat, null) }, label = { Text("Чаты") })
                NavigationBarItem(selectedTab == 1, { selectedTab = 1 }, icon = { Icon(Icons.Default.People, null) }, label = { Text("Контакты") })
                NavigationBarItem(selectedTab == 2, { selectedTab = 2 }, icon = { Icon(Icons.Default.Settings, null) }, label = { Text("Настройки") })
            }
        }
    ) { padding ->
        when (selectedTab) {
            0 -> ChatList(
                chats = chats,
                loading = loading,
                error = loadError,
                modifier = Modifier.padding(padding),
                onRetry = { kotlinx.coroutines.CoroutineScope(Dispatchers.Main).launch { refreshChats() } },
                onChatClick = { selectedChat = it }
            )
            1 -> PlaceholderPage("Контакты", "Здесь появятся контакты KorGram.", Modifier.padding(padding))
            else -> PlaceholderPage("Настройки", "Профиль, конфиденциальность и устройства.", Modifier.padding(padding))
        }
    }
}

@Composable
private fun ChatList(
    chats: List<ChatSummary>,
    loading: Boolean,
    error: String?,
    modifier: Modifier = Modifier,
    onRetry: () -> Unit,
    onChatClick: (ChatSummary) -> Unit
) {
    Column(modifier.fillMaxSize()) {
        Column(Modifier.fillMaxWidth().background(Color.White).padding(horizontal = 20.dp, vertical = 18.dp)) {
            Text("KorGram", style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold, color = Color(0xFF173B62))
            Text("Сообщения рядом", style = MaterialTheme.typography.bodyMedium, color = Color.Gray)
        }
        when {
            loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { CircularProgressIndicator() }
            error != null -> Column(
                Modifier.fillMaxSize().padding(24.dp),
                verticalArrangement = Arrangement.Center,
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                Text(error, color = Color.Gray)
                Button(onClick = onRetry, modifier = Modifier.padding(top = 12.dp)) { Text("Повторить") }
            }
            chats.isEmpty() -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Text("Пока чатов нет", color = Color.Gray)
            }
            else -> LazyColumn(Modifier.fillMaxSize()) {
                items(chats, key = { it.id }) { chat ->
                    Row(
                        Modifier.fillMaxWidth().clickable { onChatClick(chat) }.padding(horizontal = 16.dp, vertical = 12.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(
                            Modifier.size(52.dp).background(Color(0xFFDCEBFA), CircleShape),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(chat.displayTitle.take(1).uppercase(), color = Color(0xFF246DB4), fontWeight = FontWeight.Bold)
                        }
                        Column(Modifier.weight(1f).padding(start = 12.dp)) {
                            Text(chat.displayTitle, fontWeight = FontWeight.SemiBold)
                            Text(
                                chat.lastMessage.ifBlank { if (chat.type == "group") "Общий чат KorGram" else "Новый диалог" },
                                color = Color.Gray,
                                style = MaterialTheme.typography.bodyMedium,
                                maxLines = 1
                            )
                        }
                        if (chat.unreadCount > 0) {
                            Surface(shape = CircleShape, color = Color(0xFF2878D0)) {
                                Text(chat.unreadCount.toString(), color = Color.White, modifier = Modifier.padding(horizontal = 7.dp, vertical = 3.dp), style = MaterialTheme.typography.labelSmall)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ConversationScreen(
    apiBaseUrl: String,
    sessionToken: String,
    chat: ChatSummary,
    onBack: () -> Unit
) {
    var messages by remember(chat.id) { mutableStateOf<List<MessageSummary>>(emptyList()) }
    var loading by remember(chat.id) { mutableStateOf(true) }
    var error by remember(chat.id) { mutableStateOf<String?>(null) }

    LaunchedEffect(chat.id, sessionToken) {
        loading = true
        error = null
        try {
            messages = withContext(Dispatchers.IO) { KorGramApi.getMessages(apiBaseUrl, sessionToken, chat.id) }
        } catch (failure: Exception) {
            error = failure.message ?: "Не удалось загрузить сообщения."
        } finally {
            loading = false
        }
    }

    Column(Modifier.fillMaxSize().background(Color(0xFFF4F7FB))) {
        Row(
            Modifier.fillMaxWidth().background(Color.White).padding(horizontal = 8.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            IconButton(onClick = onBack) { Icon(Icons.Default.ArrowBack, contentDescription = "Назад") }
            Column(Modifier.weight(1f)) {
                Text(chat.displayTitle, fontWeight = FontWeight.SemiBold)
                Text(if (chat.type == "group") "Общий чат" else "Личный чат", color = Color.Gray, style = MaterialTheme.typography.labelSmall)
            }
        }
        when {
            loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { CircularProgressIndicator() }
            error != null -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { Text(error!!, color = Color.Gray) }
            messages.isEmpty() -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { Text("Пока нет сообщений", color = Color.Gray) }
            else -> LazyColumn(
                Modifier.fillMaxSize().padding(horizontal = 12.dp, vertical = 8.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                items(messages, key = { it.id }) { message ->
                    val fromKorGram = message.senderAccountId == chat.peerAccountId
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = if (fromKorGram) Arrangement.Start else Arrangement.End
                    ) {
                        Surface(
                            color = if (fromKorGram) Color.White else Color(0xFFDCEBFA),
                            shape = RoundedCornerShape(16.dp),
                            shadowElevation = 1.dp,
                            modifier = Modifier.fillMaxWidth(0.86f)
                        ) {
                            Column(Modifier.padding(12.dp)) {
                                if (chat.type == "group" || fromKorGram) {
                                    Text(
                                        if (fromKorGram) chat.displayTitle else "Участник",
                                        color = Color(0xFF2878D0),
                                        style = MaterialTheme.typography.labelSmall,
                                        fontWeight = FontWeight.SemiBold
                                    )
                                }
                                Text(message.body, color = Color(0xFF1E2935))
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PlaceholderPage(title: String, description: String, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxSize().padding(24.dp), verticalArrangement = Arrangement.Center) {
        Text(title, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
        Text(description, color = Color.Gray, modifier = Modifier.padding(top = 8.dp))
    }
}
