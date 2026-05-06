import 'package:flutter/material.dart';
import 'package:sevisa_kiosk/models/candidate.dart';
import 'package:sevisa_kiosk/services/api_service.dart';

void main() {
  runApp(const SevisaKiosk());
}

class SevisaKiosk extends StatelessWidget {
  const SevisaKiosk({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'SEVISA | Terminal de Votación',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        brightness: Brightness.dark,
        primaryColor: Colors.blueAccent,
        scaffoldBackgroundColor: const Color(0xFF0F0F0F),
        fontFamily: 'Roboto',
        useMaterial3: true,
        cardTheme: const CardThemeData(
          color: Color(0xFF1E1E1E),
          elevation: 0,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(12))),
        ),
      ),
      home: const AuthScreen(),
    );
  }
}

class AuthScreen extends StatefulWidget {
  const AuthScreen({super.key});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> {
  final _dniController = TextEditingController();
  final _apiService = ApiService();
  bool _isLoading = false;

  void _handleLogin() async {
    if (_dniController.text.isEmpty) return;

    setState(() => _isLoading = true);
    final token = await _apiService.authenticate(_dniController.text);
    setState(() => _isLoading = false);

    if (token != null && mounted) {
      Navigator.push(
        context,
        MaterialPageRoute(builder: (context) => VotingScreen(token: token)),
      );
    } else if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Error de autenticación. Verifique su DNI.')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Container(
        decoration: BoxDecoration(
          gradient: RadialGradient(
            center: Alignment.center,
            radius: 1.5,
            colors: [Colors.blue.withAlpha(25), Colors.transparent],
          ),
        ),
        child: Center(
          child: SingleChildScrollView(
            child: Column(
              children: [
                const Icon(Icons.shield_outlined, size: 80, color: Colors.blueAccent),
                const SizedBox(height: 20),
                const Text('SEVISA', style: TextStyle(fontSize: 40, fontWeight: FontWeight.w900, letterSpacing: 4)),
                const Text('SISTEMA DE VOTACIÓN ÍNTEGRA Y SEGURA', style: TextStyle(color: Colors.white54, fontSize: 12, letterSpacing: 1.2)),
                const SizedBox(height: 60),
                Container(
                  width: 350,
                  padding: const EdgeInsets.all(32),
                  decoration: BoxDecoration(
                    color: const Color(0xFF1A1A1A),
                    borderRadius: BorderRadius.circular(24),
                    border: Border.all(color: Colors.white10),
                  ),
                  child: Column(
                    children: [
                      const Text('IDENTIFICACIÓN', style: TextStyle(fontWeight: FontWeight.bold, color: Colors.blueAccent)),
                      const SizedBox(height: 24),
                      TextField(
                        controller: _dniController,
                        style: const TextStyle(fontSize: 20),
                        textAlign: TextAlign.center,
                        decoration: InputDecoration(
                          hintText: 'Ingrese DNI',
                          filled: true,
                          fillColor: Colors.black26,
                          border: OutlineInputBorder(borderRadius: BorderRadius.circular(12), borderSide: BorderSide.none),
                        ),
                        keyboardType: TextInputType.number,
                      ),
                      const SizedBox(height: 24),
                      SizedBox(
                        width: double.infinity,
                        height: 56,
                        child: ElevatedButton(
                          onPressed: _isLoading ? null : _handleLogin,
                          style: ElevatedButton.styleFrom(
                            backgroundColor: Colors.blueAccent,
                            foregroundColor: Colors.white,
                            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                          ),
                          child: _isLoading 
                            ? const CircularProgressIndicator(color: Colors.white) 
                            : const Text('ACCEDER', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 100),
                const Text('v2026.1.0 - Terminal Certificada', style: TextStyle(color: Colors.white24, fontSize: 10)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class VotingScreen extends StatelessWidget {
  final String token;
  final _apiService = ApiService();
  
  VotingScreen({super.key, required this.token});

  final List<Candidate> candidates = [
    Candidate(id: 'C-01', name: 'Innovación Digital', icon: '🚀'),
    Candidate(id: 'C-02', name: 'Fuerza Ciudadana', icon: '⚖️'),
    Candidate(id: 'C-03', name: 'Unión por el Clima', icon: '🌿'),
    Candidate(id: 'C-04', name: 'Partido del Futuro', icon: '🔭'),
  ];

  void _confirmVote(BuildContext context, Candidate candidate) async {
    final bool? confirmed = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        backgroundColor: const Color(0xFF1A1A1A),
        title: const Text('¿CONFIRMAR VOTO?'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(candidate.icon, style: const TextStyle(fontSize: 60)),
            const SizedBox(height: 10),
            Text(candidate.name, style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold)),
            const SizedBox(height: 20),
            const Text(
              'Una vez confirmado, su voto será cifrado y firmado digitalmente. No podrá ser modificado.',
              textAlign: TextAlign.center,
              style: TextStyle(color: Colors.white54, fontSize: 12),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('CANCELAR', style: TextStyle(color: Colors.redAccent))),
          ElevatedButton(onPressed: () => Navigator.pop(context, true), child: const Text('CONFIRMAR')),
        ],
      ),
    );

    if (confirmed == true && context.mounted) {
      final success = await _apiService.castVote(candidate.id, token);
      if (success && context.mounted) {
        Navigator.pushAndRemoveUntil(
          context,
          MaterialPageRoute(builder: (context) => const FinalScreen()),
          (route) => false,
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('ELECCIONES GENERALES 2026', style: TextStyle(fontSize: 14, letterSpacing: 2, fontWeight: FontWeight.bold)),
        centerTitle: true,
        backgroundColor: Colors.transparent,
        automaticallyImplyLeading: false,
      ),
      body: Padding(
        padding: const EdgeInsets.all(32.0),
        child: GridView.builder(
          gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: 2,
            crossAxisSpacing: 24,
            mainAxisSpacing: 24,
            childAspectRatio: 1.1,
          ),
          itemCount: candidates.length,
          itemBuilder: (context, index) {
            final c = candidates[index];
            return InkWell(
              onTap: () => _confirmVote(context, c),
              borderRadius: BorderRadius.circular(20),
              child: Container(
                decoration: BoxDecoration(
                  color: const Color(0xFF1A1A1A),
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: Colors.white10),
                ),
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Text(c.icon, style: const TextStyle(fontSize: 50)),
                    const SizedBox(height: 16),
                    Text(c.name, style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
                    Text(c.id, style: const TextStyle(color: Colors.blueAccent, fontWeight: FontWeight.bold, fontSize: 12)),
                  ],
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}

class FinalScreen extends StatelessWidget {
  const FinalScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            const Icon(Icons.verified_user, size: 100, color: Colors.greenAccent),
            const SizedBox(height: 24),
            const Text('VOTO REGISTRADO', style: TextStyle(fontSize: 32, fontWeight: FontWeight.bold)),
            const Text('Gracias por participar en el proceso democrático.', style: TextStyle(color: Colors.white54)),
            const SizedBox(height: 48),
            const Text('Su recibo digital ha sido enviado al sistema de auditoría.', style: TextStyle(fontSize: 10, color: Colors.white24)),
            const SizedBox(height: 60),
            ElevatedButton(
              onPressed: () => Navigator.pushAndRemoveUntil(context, MaterialPageRoute(builder: (context) => const AuthScreen()), (r) => false),
              child: const Text('FINALIZAR'),
            ),
          ],
        ),
      ),
    );
  }
}
