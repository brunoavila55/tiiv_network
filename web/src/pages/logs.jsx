import { ScrollText } from 'lucide-react'
import { Link } from 'react-router'
import { buttonClass, EmptyState, PageHeader } from '../components/ui'
import { useTitle } from '../lib/hooks'

export default function LogsPage() {
  useTitle('Logs')
  return (
    <>
      <PageHeader title="Logs" />
      <EmptyState icon={ScrollText} title="O recebimento de logs ainda não está disponível" action={<Link to="/achados" className={buttonClass()}>Ver achados</Link>}>
        Esta versão analisa as configurações enviadas. Os logs dos equipamentos chegam na próxima entrega.
      </EmptyState>
    </>
  )
}
