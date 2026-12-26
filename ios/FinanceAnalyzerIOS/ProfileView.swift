import SwiftUI

struct ProfileView: View {
    @EnvironmentObject private var session: SessionStore

    var body: some View {
        NavigationStack {
            List {
                Section("Аккаунт") {
                    if let userID = session.userID {
                        row("User ID", "\(userID)")
                    }

                    row("Роль", session.role ?? "user")
                    row("Токен активен", session.isAuthorized ? "Да" : "Нет")

                    if let expiresAt = session.expiresAt {
                        row("Истекает", expiresAt.formatted(date: .abbreviated, time: .shortened))
                    }
                }

                Section {
                    Button(role: .destructive) {
                        session.logout()
                    } label: {
                        Label("Выйти из аккаунта", systemImage: "rectangle.portrait.and.arrow.right")
                    }
                }
            }
            .navigationTitle("Профиль")
        }
    }

    private func row(_ title: String, _ value: String) -> some View {
        HStack {
            Text(title)
                .foregroundStyle(.secondary)

            Spacer()

            Text(value)
                .fontWeight(.medium)
        }
    }
}
