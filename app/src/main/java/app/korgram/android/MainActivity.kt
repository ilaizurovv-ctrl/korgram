package app.korgram.android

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
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Chat
import androidx.compose.material.icons.filled.People
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { KorGramApp() }
    }
}

private data class DemoChat(val title: String, val message: String, val time: String, val unread: Int)

@Composable
private fun KorGramApp() {
    var selectedTab by remember { mutableIntStateOf(0) }
    var phone by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var codeRequested by remember { mutableStateOf(false) }
    val chats = listOf(
        DemoChat("Команда KorGram", "Добро пожаловать в KorGram", "12:40", 2),
        DemoChat("Избранное", "Заметки и сохранённые сообщения", "Вчера", 0),
        DemoChat("Обновления", "Здесь будут новости KorGram", "Пн", 0)
    )

    MaterialTheme(
        colorScheme = MaterialTheme.colorScheme.copy(
            primary = Color(0xFF2878D0),
            secondary = Color(0xFF55A7E8),
            background = Color(0xFFF4F7FB)
        )
    ) {
        Scaffold(
            containerColor = MaterialTheme.colorScheme.background,
            bottomBar = {
                NavigationBar {
                    NavigationBarItem(selectedTab == 0, { selectedTab = 0 }, icon = { androidx.compose.material3.Icon(Icons.Default.Chat, null) }, label = { Text("Чаты") })
                    NavigationBarItem(selectedTab == 1, { selectedTab = 1 }, icon = { androidx.compose.material3.Icon(Icons.Default.People, null) }, label = { Text("Контакты") })
                    NavigationBarItem(selectedTab == 2, { selectedTab = 2 }, icon = { androidx.compose.material3.Icon(Icons.Default.Settings, null) }, label = { Text("Настройки") })
                }
            }
        ) { padding ->
            when (selectedTab) {
                0 -> ChatList(chats, Modifier.padding(padding))
                1 -> PlaceholderPage("Контакты", "Здесь появятся контакты KorGram.")
                else -> PlaceholderPage("Настройки", "Профиль, конфиденциальность и устройства.")
            }
            if (selectedTab == 0 && chats.isEmpty()) Spacer(Modifier)
        }
    }
}

@Composable
private fun ChatList(chats: List<DemoChat>, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxSize()) {
        Column(Modifier.fillMaxWidth().background(Color.White).padding(horizontal = 20.dp, vertical = 18.dp)) {
            Text("KorGram", style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold, color = Color(0xFF173B62))
            Text("Сообщения рядом", style = MaterialTheme.typography.bodyMedium, color = Color.Gray)
        }
        LazyColumn(Modifier.fillMaxSize()) {
            items(chats) { chat ->
                Row(
                    Modifier.fillMaxWidth().clickable { }.padding(horizontal = 16.dp, vertical = 12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Box(
                        Modifier.size(52.dp).clip(CircleShape).background(Color(0xFFDCEBFA)),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(chat.title.take(1), color = Color(0xFF246DB4), fontWeight = FontWeight.Bold)
                    }
                    Column(Modifier.weight(1f).padding(start = 12.dp)) {
                        Text(chat.title, fontWeight = FontWeight.SemiBold)
                        Text(chat.message, color = Color.Gray, style = MaterialTheme.typography.bodyMedium)
                    }
                    Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        Text(chat.time, color = Color.Gray, style = MaterialTheme.typography.labelSmall)
                        if (chat.unread > 0) {
                            Surface(shape = CircleShape, color = Color(0xFF2878D0)) {
                                Text(chat.unread.toString(), color = Color.White, modifier = Modifier.padding(horizontal = 7.dp, vertical = 3.dp), style = MaterialTheme.typography.labelSmall)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PlaceholderPage(title: String, description: String) {
    Column(Modifier.fillMaxSize().padding(24.dp), verticalArrangement = Arrangement.Center) {
        Text(title, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
        Text(description, color = Color.Gray, modifier = Modifier.padding(top = 8.dp))
    }
}
