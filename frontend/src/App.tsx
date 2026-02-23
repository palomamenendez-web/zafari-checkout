import { CheckoutProvider } from './context/CheckoutContext';
import { Header } from './components/layout/Header';
import { PageContainer } from './components/layout/PageContainer';
import { CheckoutPage } from './pages/CheckoutPage';

export default function App() {
  return (
    <CheckoutProvider>
      <div className="min-h-screen bg-gray-50">
        <Header />
        <PageContainer>
          <CheckoutPage />
        </PageContainer>
      </div>
    </CheckoutProvider>
  );
}
