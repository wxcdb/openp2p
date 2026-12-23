# Keep gomobile generated bindings and entry points
-keep class go.** { *; }
-keep class openp2p.** { *; }
-keep class cn.openp2p.OpenP2PService { *; }
-keep class cn.openp2p.OpenP2PService$LocalBinder { *; }
-keep class cn.openp2p.BootReceiver { *; }
-keep class cn.openp2p.ui.** { *; }

# gomobile JNI glue relies on reflection and JNI naming
-dontwarn go.**
-dontwarn openp2p.**
-dontwarn org.conscrypt.**
-dontwarn org.bouncycastle.**
-dontwarn org.openjsse.**

# Remove verbose/debug logs from release code
-assumenosideeffects class android.util.Log {
    public static int v(...);
    public static int d(...);
    public static int i(...);
}