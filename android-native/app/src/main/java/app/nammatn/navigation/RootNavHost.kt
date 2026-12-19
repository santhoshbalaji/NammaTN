package app.nammatn.navigation

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.core.di.LocalAppContainer
import app.nammatn.feature.appconfig.UpdateRequiredScreen
import app.nammatn.feature.auth.LoginScreen
import app.nammatn.feature.auth.SessionState
import app.nammatn.feature.auth.SessionViewModel
import app.nammatn.feature.auth.StaffLoginScreen
import app.nammatn.ui.LoadingState
import app.nammatn.ui.containerViewModel

@Composable
fun RootNavHost() {
    val container = LocalAppContainer.current
    val appConfig by container.appConfig.collectAsStateWithLifecycle()

    // Hard gate: a build the backend marks unsupported can't proceed past this.
    if (appConfig?.upgradeRequired == true) {
        UpdateRequiredScreen()
        return
    }

    val session: SessionViewModel = containerViewModel { SessionViewModel(it) }
    val state by session.state.collectAsStateWithLifecycle()

    val destination = when (state) {
        SessionState.Loading -> "loading"
        is SessionState.Authed, SessionState.Guest -> "main"
        SessionState.Unauthed -> "auth"
    }
    AnimatedContent(
        targetState = destination,
        transitionSpec = { fadeIn() togetherWith fadeOut() },
        label = "session",
    ) { target ->
        when (target) {
            "loading" -> Box(Modifier.fillMaxSize()) { LoadingState() }
            "main" -> MainScaffold(session)
            else -> AuthFlow(session)
        }
    }
}

@Composable
private fun AuthFlow(session: SessionViewModel) {
    val nav = rememberNavController()
    NavHost(navController = nav, startDestination = "login") {
        composable("login") {
            LoginScreen(session = session, onStaffLogin = { nav.navigate("staff") })
        }
        composable("staff") {
            StaffLoginScreen(session = session, onBack = { nav.popBackStack() })
        }
    }
}
