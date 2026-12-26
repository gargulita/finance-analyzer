import UIKit
import SwiftUI

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    private let session = SessionStore()

    private lazy var transactions = TransactionStore(session: session)
    private lazy var budgets = BudgetStore(session: session)
    private lazy var reports = ReportStore(session: session)

    func scene(
        _ scene: UIScene,
        willConnectTo sessionScene: UISceneSession,
        options connectionOptions: UIScene.ConnectionOptions
    ) {
        guard let windowScene = scene as? UIWindowScene else { return }

        let window = UIWindow(windowScene: windowScene)
        self.window = window

        if session.isAuthorized {
            showMain()
        } else {
            showLogin()
        }

        window.makeKeyAndVisible()
    }

    func showLogin() {
        let loginVC = LoginViewController()

        loginVC.onAuthorized = { [weak self] token, expiresAt, role in
            self?.session.save(token: token, expiresAt: expiresAt, role: role)
            self?.showMain()
        }

        window?.rootViewController = UINavigationController(rootViewController: loginVC)
    }

    func showMain() {
        let root = FinanceRootView()
            .environmentObject(session)
            .environmentObject(transactions)
            .environmentObject(budgets)
            .environmentObject(reports)
            .onReceive(session.logoutPublisher) { [weak self] in
                self?.transactions.reset()
                self?.budgets.reset()
                self?.reports.reset()
                self?.showLogin()
            }

        window?.rootViewController = UIHostingController(rootView: root)
    }
}
