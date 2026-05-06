class Candidate {
  final String id;
  final String name;
  final String icon;

  Candidate({required this.id, required this.name, required this.icon});

  factory Candidate.fromJson(Map<String, dynamic> json) {
    return Candidate(
      id: json['id'],
      name: json['name'],
      icon: json['icon'],
    );
  }
}
