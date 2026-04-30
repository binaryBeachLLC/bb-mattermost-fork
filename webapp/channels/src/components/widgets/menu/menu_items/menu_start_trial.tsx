// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {useIntl} from 'react-intl';
import {useSelector} from 'react-redux';
import styled from 'styled-components';

import {getLicense} from 'mattermost-redux/selectors/entities/general';

import ExternalLink from 'components/external_link';

import {LicenseLinks, LicenseSkus} from 'utils/constants';

import './menu_item.scss';

const FreeVersionBadge = styled.div`
     position: relative;
     top: 1px;
     display: flex;
     padding: 2px 6px;
     border-radius: var(--radius-s);
     margin-bottom: 6px;
     background: rgba(var(--center-channel-color-rgb), 0.08);
     color: rgba(var(--center-channel-color-rgb), 0.75);
     font-family: 'Open Sans', sans-serif;
     font-size: 10px;
     font-weight: 600;
     letter-spacing: 0.025em;
     line-height: 16px;
`;

type Props = {
    id: string;
}

const MenuStartTrial = (props: Props): JSX.Element | null => {
    const {formatMessage} = useIntl();

    const license = useSelector(getLicense);
    const isCurrentLicensed = license?.IsLicensed;
    const skuShortName = license?.SkuShortName;

    // If licensed and NOT Entry, return null
    if (isCurrentLicensed === 'true' && skuShortName !== LicenseSkus.Entry) {
        return null;
    }

    // Determine badge text and description based on license type
    const isEntryLicense = isCurrentLicensed === 'true' && skuShortName === LicenseSkus.Entry;

    // binarybeachio: replace upstream's "TEAM EDITION / This is the free
    // unsupported edition of Mattermost" with a fork-credit + source-link
    // message. Edition badge dropped (irrelevant for forked deployment).
    return (
        <li
            className={'MenuStartTrial'}
            role='menuitem'
            id={props.id}
        >
            <FreeVersionBadge>{isEntryLicense ? 'ENTRY' : 'CUSTOM'}</FreeVersionBadge>
            <div className='editionText'>
                {'Customized fork of '}
                <ExternalLink
                    location='menu_start_trial.bb-source-link'
                    href='https://mattermost.com/'
                >
                    {'Mattermost'}
                </ExternalLink>
                {' by Binary Beach LLC · '}
                <ExternalLink
                    location='menu_start_trial.bb-source-link'
                    href='https://github.com/binarybeachllc/bb-mattermost-fork'
                >
                    {'source'}
                </ExternalLink>
            </div>
        </li>
    );
};

export default MenuStartTrial;
