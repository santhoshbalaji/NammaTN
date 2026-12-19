package app.nammatn.ui

import androidx.compose.runtime.Composable
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import app.nammatn.core.di.AppContainer
import app.nammatn.core.di.LocalAppContainer

/**
 * Builds (and remembers) a ViewModel from the [AppContainer], so feature view
 * models can be constructed with their service dependencies without a DI graph.
 */
@Composable
inline fun <reified VM : ViewModel> containerViewModel(
    key: String? = null,
    crossinline create: (AppContainer) -> VM,
): VM {
    val container = LocalAppContainer.current
    return viewModel(key = key, factory = viewModelFactory {
        initializer { create(container) }
    })
}
