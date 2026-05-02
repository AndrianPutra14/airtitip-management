import 'package:flutter/material.dart';
import 'package:airtitip/screens/splash_screen.dart';

void main() {
  runApp(const AirTitipApp());
}

class AirTitipApp extends StatelessWidget {
  const AirTitipApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'AirTitip',
      theme: ThemeData(
        primarySwatch: Colors.blue,
        useMaterial3: true,
      ),
      home: const SplashScreen(),
      debugShowCheckedModeBanner: false,
    );
  }
}