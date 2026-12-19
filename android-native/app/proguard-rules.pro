# kotlinx.serialization
-keepattributes *Annotation*, InnerClasses
-dontnote kotlinx.serialization.**
-keepclassmembers class app.nammatn.** {
    *** Companion;
}
-keepclasseswithmembers class app.nammatn.** {
    kotlinx.serialization.KSerializer serializer(...);
}
-keep,includedescriptorclasses class app.nammatn.**$$serializer { *; }
