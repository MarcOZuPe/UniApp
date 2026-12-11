import { useEffect } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';

import RutaProtegida from '../presentation/components/RutaProtegida.jsx';
import RutaProtegidaConRetorno from '../presentation/components/RutaProtegidaConRetorno.jsx';
import DisenoApp from '../presentation/components/DisenoApp.jsx';
import DisenoAcceso from '../presentation/components/DisenoAcceso.jsx';
import { cargarSesion } from '../application/acceso/sesion.js';

import Inicio from '../presentation/pages/acceso/Inicio.jsx';
import Ingreso from '../presentation/pages/acceso/Ingreso.jsx';
import NoAutorizado from '../presentation/pages/acceso/NoAutorizado.jsx';
import Recuperar from '../presentation/pages/acceso/Recuperar.jsx';
import Registro from '../presentation/pages/acceso/Registro.jsx';
import Restablecer from '../presentation/pages/acceso/Restablecer.jsx';
import Confirmar from '../presentation/pages/acceso/Confirmar.jsx';
import Coordinacion from '../presentation/pages/acceso/Coordinacion.jsx';
import GestionarCoordinadores from '../presentation/pages/acceso/GestionarCoordinadores.jsx';
import Administracion from '../presentation/pages/acceso/Administracion.jsx';
import Perfil from '../presentation/pages/acceso/Perfil.jsx';

import Disponibilidad from '../presentation/pages/oferta/Disponibilidad.jsx';
import FormularioReserva from '../presentation/pages/reserva/FormularioReserva.jsx';
import Agenda from '../presentation/pages/reserva/Agenda.jsx';
import DetalleSesion from '../presentation/pages/sesion/DetalleSesion.jsx';
import Notificaciones from '../presentation/pages/sesion/Notificaciones.jsx';
import RevisionMinutos from '../presentation/pages/sesion/RevisionMinutos.jsx';
import ReporteMinutos from '../presentation/pages/sesion/ReporteMinutos.jsx';

import VincularEscolar from '../presentation/pages/apoderado/VincularEscolar.jsx';
import PanelEscolares from '../presentation/pages/apoderado/PanelEscolares.jsx';
import AceptarVinculacion from '../presentation/pages/apoderado/AceptarVinculacion.jsx';
import MiApoderado from '../presentation/pages/apoderado/MiApoderado.jsx';

import ExpedienteTutor from '../presentation/pages/tutor/ExpedienteTutor.jsx';
import RevisarTutores from '../presentation/pages/tutor/RevisarTutores.jsx';
import TutoresAprobados from '../presentation/pages/tutor/TutoresAprobados.jsx';

import Catalogo from '../presentation/pages/catalogo/Catalogo.jsx';
import GestionarCatalogo from '../presentation/pages/catalogo/GestionarCatalogo.jsx';
import Incidentes from '../presentation/pages/incidente/Incidentes.jsx';
import NuevoIncidente from '../presentation/pages/incidente/NuevoIncidente.jsx';

export default function App() {
    useEffect(() => {
        void cargarSesion();
    }, []);

    return (
        <BrowserRouter>
            <Routes>
                {/* Pantallas de acceso, sin barra lateral */}
                <Route element={<DisenoAcceso />}>
                <Route path="/ingreso" element={<Ingreso />} />
                <Route path="/registro" element={<Registro />} />
                <Route path="/recuperar" element={<Recuperar />} />
                <Route path="/restablecer" element={<Restablecer />} />
                <Route path="/confirmar" element={<Confirmar />} />
                <Route path="/no-autorizado" element={<NoAutorizado />} />
                </Route>

                {/* Pantallas con barra lateral de navegación */}
                <Route element={<DisenoApp />}>
                <Route path="/catalogo" element={<Catalogo />} />

                <Route
                    path="/perfil"
                    element={
                        <RutaProtegida>
                            <Perfil />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <Coordinacion />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/coordinadores"
                    element={
                        <RutaProtegida roles={['coordinador_general']}>
                            <GestionarCoordinadores />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/administracion"
                    element={
                        <RutaProtegida roles={['administrador']}>
                            <Administracion />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/tutores"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <RevisarTutores />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/tutores/aprobados"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <TutoresAprobados />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/minutos"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <RevisionMinutos />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/reportes"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <ReporteMinutos />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/coordinacion/catalogo"
                    element={
                        <RutaProtegida roles={['coordinador', 'coordinador_general']}>
                            <GestionarCatalogo />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/incidentes"
                    element={
                        <RutaProtegida roles={['escolar', 'apoderado', 'coordinador', 'coordinador_general']}>
                            <Incidentes />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/incidentes/nuevo"
                    element={
                        <RutaProtegida roles={['escolar', 'apoderado']}>
                            <NuevoIncidente />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/expediente"
                    element={
                        <RutaProtegida roles={['tutor']}>
                            <ExpedienteTutor />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/tutor/disponibilidad"
                    element={
                        <RutaProtegida roles={['tutor']}>
                            <Disponibilidad />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/reservar"
                    element={
                        <RutaProtegida roles={['escolar']}>
                            <FormularioReserva />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/sesiones/:id"
                    element={
                        <RutaProtegida roles={['tutor', 'escolar']}>
                            <DetalleSesion />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/agenda"
                    element={
                        <RutaProtegida roles={['escolar', 'tutor']}>
                            <Agenda />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/notificaciones"
                    element={
                        <RutaProtegida roles={['escolar', 'tutor']}>
                            <Notificaciones />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/apoderado/vincular"
                    element={
                        <RutaProtegida roles={['apoderado']}>
                            <VincularEscolar />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/panel_escolares"
                    element={
                        <RutaProtegida roles={['apoderado']}>
                            <PanelEscolares />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/vinculacion/aceptar"
                    element={
                        <RutaProtegidaConRetorno roles={['escolar']}>
                            <AceptarVinculacion />
                        </RutaProtegidaConRetorno>
                    }
                />

                <Route
                    path="/mi-apoderado"
                    element={
                        <RutaProtegida roles={['escolar']}>
                            <MiApoderado />
                        </RutaProtegida>
                    }
                />

                <Route
                    path="/"
                    element={
                        <RutaProtegida>
                            <Inicio />
                        </RutaProtegida>
                    }
                />
                </Route>

                <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
        </BrowserRouter>
    );
}
