package app.nammatn.feature.location

import android.Manifest
import android.annotation.SuppressLint
import android.content.Context
import android.content.pm.PackageManager
import androidx.core.content.ContextCompat
import com.google.android.gms.location.CurrentLocationRequest
import com.google.android.gms.location.LocationServices
import com.google.android.gms.location.Priority
import kotlinx.coroutines.CancellableContinuation
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

class LocationException(message: String) : Exception(message)

data class LocationResult(val latitude: Double, val longitude: Double, val accuracy: Float)

/**
 * Single-fix location helper backed by the fused location provider.
 * Permission must already be granted by the caller (screens use the runtime
 * permission flow); mirrors the iOS `LocationService.current()`.
 */
class LocationService(private val context: Context) {

    private val client = LocationServices.getFusedLocationProviderClient(context)

    val hasPermission: Boolean
        get() = ContextCompat.checkSelfPermission(
            context, Manifest.permission.ACCESS_FINE_LOCATION,
        ) == PackageManager.PERMISSION_GRANTED ||
            ContextCompat.checkSelfPermission(
                context, Manifest.permission.ACCESS_COARSE_LOCATION,
            ) == PackageManager.PERMISSION_GRANTED

    @SuppressLint("MissingPermission")
    suspend fun current(): LocationResult {
        if (!hasPermission) {
            throw LocationException("Location access denied. Enable it in Settings › NammaTN › Location.")
        }
        val request = CurrentLocationRequest.Builder()
            .setPriority(Priority.PRIORITY_HIGH_ACCURACY)
            .setDurationMillis(15_000)
            .setMaxUpdateAgeMillis(60_000)
            .build()

        return suspendCancellableCoroutine { cont: CancellableContinuation<LocationResult> ->
            client.getCurrentLocation(request, null)
                .addOnSuccessListener { loc ->
                    if (loc == null) {
                        cont.resumeWithException(LocationException("Could not get your location. Try again."))
                    } else {
                        cont.resume(LocationResult(loc.latitude, loc.longitude, loc.accuracy))
                    }
                }
                .addOnFailureListener { e ->
                    cont.resumeWithException(LocationException(e.message ?: "Location services are unavailable."))
                }
        }
    }
}
